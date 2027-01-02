package interactor_test

import (
	"path/filepath"
	"testing"

	"github.com/c18t/nippo-cli/internal/core"
	"github.com/c18t/nippo-cli/internal/domain/model"
	"github.com/c18t/nippo-cli/internal/domain/service"
	"github.com/c18t/nippo-cli/internal/inject"
	"github.com/c18t/nippo-cli/internal/usecase/interactor"
	"github.com/c18t/nippo-cli/internal/usecase/port"
)

// recordingTemplateService keeps the data passed for each output file
type recordingTemplateService struct {
	saved map[string]any
}

func (r *recordingTemplateService) SaveTo(path, templateName string, data any) error {
	r.saved[filepath.Base(path)] = data
	return nil
}

func TestBuildCommandInteractor_Handle_ArchiveLinks(t *testing.T) {
	env := core.SetupTestEnv(t)
	defer env.Cleanup()

	core.Cfg.Project.DriveFolderId = "test-folder-id"
	core.Cfg.Project.SiteUrl = "https://example.com"

	// There is no nippo in 2024-02
	nippos := []model.Nippo{}
	for _, name := range []string{"2023-12-31.md", "2024-01-15.md", "2024-03-01.md"} {
		nippos = append(nippos, model.Nippo{
			Date:    model.NewNippoDate(name),
			Content: []byte("content"),
		})
	}

	templates := &recordingTemplateService{saved: map[string]any{}}
	mockPres := &mockBuildCommandPresenter{}
	injector := inject.NewTestInjector(&inject.TestBasePackageOptions{
		AssetRepository:       &mockAssetRepository{},
		LocalNippoQuery:       &mockLocalNippoQuery{nippos: nippos},
		NippoFacade:           &mockNippoFacade{response: &service.NippoFacadeReponse{}},
		TemplateService:       templates,
		LocalFileProvider:     &mockLocalFileProvider{},
		BuildCommandPresenter: mockPres,
	})

	i, err := interactor.NewBuildCommandInteractor(injector)
	if err != nil {
		t.Fatal(err)
	}
	i.Handle(&port.BuildCommandUseCaseInputData{})
	if mockPres.summaryError != nil {
		t.Fatalf("build error = %v", mockPres.summaryError)
	}

	for _, file := range []string{"index.html", "20231231.html"} {
		content, ok := templates.saved[file].(interactor.Content)
		if !ok {
			t.Fatalf("%s was not saved", file)
		}
		if got := content.LatestMonth.PathString(); got != "202403" {
			t.Errorf("%s LatestMonth = %q, want 202403", file, got)
		}
	}

	path := func(ym *model.CalenderYearMonth) string {
		if ym == nil {
			return ""
		}
		return ym.PathString()
	}
	for _, tt := range []struct{ file, prev, next string }{
		{"202312.html", "", "202401"},
		{"202401.html", "202312", "202403"},
		{"202403.html", "202401", ""},
	} {
		archive, ok := templates.saved[tt.file].(interactor.Archive)
		if !ok {
			t.Fatalf("%s was not saved", tt.file)
		}
		if got := archive.LatestMonth.PathString(); got != "202403" {
			t.Errorf("%s LatestMonth = %q, want 202403", tt.file, got)
		}
		if got := path(archive.PrevMonth); got != tt.prev {
			t.Errorf("%s PrevMonth = %q, want %q", tt.file, got, tt.prev)
		}
		if got := path(archive.NextMonth); got != tt.next {
			t.Errorf("%s NextMonth = %q, want %q", tt.file, got, tt.next)
		}
	}
}
