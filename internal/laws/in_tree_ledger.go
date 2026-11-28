package laws

import (
	"encoding/json"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

const defaultLedgerPath = ".go-tops/baseline.json"

func workingTreeLedgerRel(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go-tops.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return defaultLedgerPath, nil
		}
		return "", err
	}
	var doc struct {
		Baseline string `yaml:"baseline"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return "", err
	}
	if doc.Baseline == "" {
		return defaultLedgerPath, nil
	}
	return doc.Baseline, nil
}

// InTreeLawCounts reads the laws ledger kind from the baseline file in the
// working tree (§6.7). Nil when there is no ledger file.
func InTreeLawCounts(dir string) (FileCounts, error) {
	rel, err := workingTreeLedgerRel(dir)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		Ledger struct {
			Laws FileCounts `json:"laws"`
		} `json:"ledger"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	if file.Ledger.Laws == nil {
		return nil, nil
	}
	return file.Ledger.Laws, nil
}
