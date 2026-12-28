package omp

import "github.com/YoanWai/agent-manager/clis/pi"

func exchangeRecord(line string) (role, text string) {
	return pi.ExchangeRecord(line, injected)
}
