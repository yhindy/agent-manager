package focus

import (
	"reflect"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// ExtendedKeyMsg is a modified key Bubble Tea reads only as an unknown CSI
// sequence, such as Shift+Enter, spelled as a tmux key name.
type ExtendedKeyMsg struct {
	Name string
}

var extendedKeyNames = map[int]string{
	9:   "Tab",
	13:  "Enter",
	27:  "Escape",
	32:  "Space",
	127: "BSpace",
}

const (
	shiftBit = 1 << iota
	altBit
	ctrlBit
)

// bindableExtendedKeys are the decoded keys a manager binding can name, as
// Bubble Tea reads their legacy form.
var bindableExtendedKeys = map[string]tea.KeyType{
	"S-Tab":   tea.KeyShiftTab,
	"C-Space": tea.KeyCtrlAt,
}

// BindableKey is the key a decoded extended name stands for, when a table can
// name it: Ctrl+Space arrives this way and is spelled ctrl+@.
func BindableKey(name string) (tea.KeyMsg, bool) {
	keyType, ok := bindableExtendedKeys[name]
	if !ok {
		return tea.KeyMsg{}, false
	}
	return tea.KeyMsg{Type: keyType}, true
}

// reachesLegacyPane reports whether tmux delivers name intact to a pane that
// never asked for extended keys. Alt alone arrives there as an ESC prefix on
// the bare key. tmux 3.1 to 3.5 turn any other modified key into the bare key,
// such as Enter for S-Enter, its name typed out, or nothing.
func reachesLegacyPane(name string) bool {
	key, alt := strings.CutPrefix(name, "M-")
	return alt && !strings.Contains(key, "-")
}

const teaPackage = "github.com/charmbracelet/bubbletea"

// ExtendedKey turns the unknown CSI sequence Bubble Tea hands the program into
// an ExtendedKeyMsg when it spells a key tmux can name, and returns any other
// message unchanged.
func ExtendedKey(msg tea.Msg) tea.Msg {
	sequence, ok := unknownCSISequence(msg)
	if !ok {
		return msg
	}
	if key, ok := MetaKey(sequence); ok {
		return key
	}
	name, ok := ExtendedKeyName(sequence)
	if !ok {
		return msg
	}
	return ExtendedKeyMsg{Name: name}
}

// Bubble Tea keeps the message type unexported, so it is matched by name.
func unknownCSISequence(msg tea.Msg) ([]byte, bool) {
	msgType := reflect.TypeOf(msg)
	if msgType == nil || msgType.Name() != "unknownCSISequenceMsg" || msgType.PkgPath() != teaPackage {
		return nil, false
	}
	if msgType.Kind() != reflect.Slice || msgType.Elem().Kind() != reflect.Uint8 {
		return nil, false
	}
	return reflect.ValueOf(msg).Bytes(), true
}

// ExtendedKeyName decodes CSI <code>;<mods> u and the xterm form
// CSI 27;<mods>;<code> ~ for Enter, Tab, Backspace, Escape and Space held
// with Shift, Alt or Ctrl. Any other key, modifier or field is refused.
func ExtendedKeyName(sequence []byte) (string, bool) {
	body, ok := strings.CutPrefix(string(sequence), "\x1b[")
	if !ok {
		return "", false
	}
	var codeField, modsField string
	if fields, ok := strings.CutSuffix(body, "u"); ok {
		codeField, modsField, ok = strings.Cut(fields, ";")
		if !ok {
			return "", false
		}
	} else if fields, ok := strings.CutSuffix(body, "~"); ok {
		parts := strings.Split(fields, ";")
		if len(parts) != 3 || parts[0] != "27" {
			return "", false
		}
		modsField, codeField = parts[1], parts[2]
	} else {
		return "", false
	}
	code, ok := decimal(codeField)
	if !ok {
		return "", false
	}
	key, ok := extendedKeyNames[code]
	if !ok {
		return "", false
	}
	mods, ok := decimal(modsField)
	if !ok {
		return "", false
	}
	bits := mods - 1
	if bits <= 0 || bits&^(shiftBit|altBit|ctrlBit) != 0 {
		return "", false
	}
	prefix := ""
	if bits&ctrlBit != 0 {
		prefix += "C-"
	}
	if bits&altBit != 0 {
		prefix += "M-"
	}
	if bits&shiftBit != 0 {
		prefix += "S-"
	}
	return prefix + key, true
}

// metaBit is xterm's Meta modifier, which iTerm reports for Option held
// with an arrow when Option is set to act as Meta.
const metaBit = 8

var metaKeys = map[byte][2]tea.KeyType{
	// bare, shifted
	'A': {tea.KeyUp, tea.KeyShiftUp},
	'B': {tea.KeyDown, tea.KeyShiftDown},
	'C': {tea.KeyRight, tea.KeyShiftRight},
	'D': {tea.KeyLeft, tea.KeyShiftLeft},
	'H': {tea.KeyHome, tea.KeyShiftHome},
	'F': {tea.KeyEnd, tea.KeyShiftEnd},
}

// MetaKey reads CSI 1;<mods> A-D/H/F with the Meta bit set, which Bubble Tea
// does not know and would drop. iTerm sends it for Option+←→ (CSI 1;9D).
// Meta is read as Alt, the modifier every agent knows, and Option+← and →
// become alt+b and alt+f: the word jump readline, the shell and the agents'
// prompts all take, where the arrow form reaches only some of them.
func MetaKey(sequence []byte) (tea.KeyMsg, bool) {
	body, ok := strings.CutPrefix(string(sequence), "\x1b[1;")
	if !ok || len(body) < 2 {
		return tea.KeyMsg{}, false
	}
	final := body[len(body)-1]
	keys, ok := metaKeys[final]
	if !ok {
		return tea.KeyMsg{}, false
	}
	mods, ok := decimal(body[:len(body)-1])
	if !ok || mods < 1 {
		return tea.KeyMsg{}, false
	}
	bits := mods - 1
	if bits&metaBit == 0 || bits&^(shiftBit|altBit|ctrlBit|metaBit) != 0 || bits&ctrlBit != 0 {
		return tea.KeyMsg{}, false
	}
	if bits&shiftBit != 0 {
		return tea.KeyMsg{Type: keys[1], Alt: true}, true
	}
	switch final {
	case 'D':
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}, Alt: true}, true
	case 'C':
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}, Alt: true}, true
	}
	return tea.KeyMsg{Type: keys[0], Alt: true}, true
}

func decimal(field string) (int, bool) {
	if field == "" || strings.Trim(field, "0123456789") != "" {
		return 0, false
	}
	value, err := strconv.Atoi(field)
	return value, err == nil
}
