package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSponsoredMessageReportFlow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, sponsoredReportResult: &model.SponsoredReportResult{
		Kind:  model.SponsoredReportChooseOption,
		Title: "Why hide this ad?",
		Options: []model.SponsoredReportOption{
			{Text: "Misleading", Option: []byte{9}},
		},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	sp := &model.SponsoredMessage{RandomID: []byte{7, 8}, CanReport: true, Title: "Ad", Text: "Try it"}
	a.reportSponsored(sp)
	waitFor(t, func() bool {
		tt.Frame()
		return a.sponsoredReportOpen.Peek() && len(a.sponsoredReportOpts) == 1
	})
	if svc.sponsoredReportCalls != 1 || len(svc.sponsoredReportOption) != 0 || string(svc.sponsoredReportRandomID) != "\x07\x08" {
		t.Fatalf("initial report call = %d random %v option %v", svc.sponsoredReportCalls, svc.sponsoredReportRandomID, svc.sponsoredReportOption)
	}
	if !tt.HasText("Why hide this ad?") || !tt.HasText("Misleading") {
		t.Fatalf("report dialog texts = %v", tt.Texts())
	}
	svc.sponsoredReportResult = &model.SponsoredReportResult{Kind: model.SponsoredReportReported}
	if err := tt.Click("Misleading"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return svc.sponsoredReportCalls == 2 && !a.sponsoredReportOpen.Peek()
	})
	if string(svc.sponsoredReportOption) != "\x09" || string(svc.sponsoredReportRandomID) != "\x07\x08" {
		t.Fatalf("submit report = random %v option %v", svc.sponsoredReportRandomID, svc.sponsoredReportOption)
	}
}
