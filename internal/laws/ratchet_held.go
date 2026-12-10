package laws

// ApplyRatchetHeld rewrites Refuse verdicts that the in-tree ledger already
// holds (§6.7 laws kind): every per-file refusal count is at or under its
// ledger entry, so the law is held, not refuse. Under hard the results are
// unchanged.
func ApplyRatchetHeld(enforce string, results []Result, refusals FileCounts, ledger FileCounts) []Result {
	if enforce != "ratchet" || ledger == nil {
		return results
	}
	out := append([]Result(nil), results...)
	for i, r := range out {
		if r.Verdict != Refuse {
			continue
		}
		files := refusals[r.ID]
		if len(files) == 0 {
			continue
		}
		if lawHeldAtLedger(files, ledger[r.ID]) {
			out[i].Verdict = Held
		}
	}
	return out
}

func lawHeldAtLedger(runByFile map[string]int, ledgerByFile map[string]int) bool {
	for file, n := range runByFile {
		entry := 0
		if ledgerByFile != nil {
			entry = ledgerByFile[file]
		}
		if n > entry {
			return false
		}
	}
	return true
}
