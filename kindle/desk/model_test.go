package main

import "testing"

func TestModelFromSerial(t *testing.T) {
	for sn, want := range map[string]string{
		"B0D4XXXXXXXXXXXX":   "Paperwhite 2",
		"9017XXXXXXXXXXXX":   "Paperwhite 2",
		"G0G1XXXXXXXXXXXX":   "",
		"G000G1XXXXXXXXXX":   "Paperwhite 3",
		"G002BHXXXXXXXXXX":   "Paperwhite Signature Edition",
		"G0022DXXXXXXXXXX":   "Kindle Basic (2022)",
		"G00A89XXXXXXXXXX":   "Kindle Basic (2024)",
		"g001q0xxxxxxxxxx\n": "Paperwhite 5",
	} {
		m, _ := modelFromSerial(sn)
		if m.Name != want {
			t.Errorf("%s: got %q, want %q", sn, m.Name, want)
		}
	}
	if m, _ := modelFromSerial("G0022DXXXXXXXXXX"); !m.Compact || m.W != 1072 {
		t.Error("Basic 2022 should be 1072 wide with Compact")
	}
	if m, _ := modelFromSerial("G000PPXXXXXXXXXX"); m.Compact {
		t.Error("Paperwhite 4 shouldn't default to Compact")
	}
	if _, ok := modelFromSerial("B0"); ok {
		t.Error("short serial")
	}
}
