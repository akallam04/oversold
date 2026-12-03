package runner

import (
	"testing"

	"github.com/akallam04/oversold/internal/targets"
)

func TestHistoryVariantKeepsTheSource(t *testing.T) {
	root, err := targets.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	v, err := targets.LoadVariant(root, "medusa", "combined-17436-16569")
	if err != nil {
		t.Fatal(err)
	}
	h := historyVariant(v)
	s := h.Source
	if s.Repository != v.Source.Repository || s.Branch != v.Source.Branch || s.Comment != v.Source.Comment || s.Author != "devedux" ||
		s.HeadSHA != v.Source.HeadSHA || s.BaseSHA != v.Source.BaseSHA || s.PR != "" || s.State != "" || s.Merged {
		t.Errorf("branch source = %+v", s)
	}
	if h.Name != "combined-17436-16569" || h.BaseVersion != "2.23.1" || len(h.Files) != 1 || h.Files[0].SHA256 != v.Files[0].SHA256 {
		t.Errorf("history variant = %+v", h)
	}

	pr, err := targets.LoadVariant(root, "medusa", "pr-17420")
	if err != nil {
		t.Fatal(err)
	}
	if s := historyVariant(pr).Source; s.PR != pr.Source.PR || s.State != "closed" || s.Merged || s.Repository != "" || s.Branch != "" || s.Comment != "" {
		t.Errorf("pull request source = %+v", s)
	}
}
