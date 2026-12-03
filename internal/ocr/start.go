//go:build !js

package ocr

import (
	"fmt"
	"log/slog"

	"github.com/4nonX/interlinea/filter/pdf"
)

// Start opens an Engine with the models in a folder and has every PDF
// read with it (pdf.UseRecogniser). "none" reads none; empty finds the
// models that come with Interlinea (FindModels), and reads none if there
// are none. What it reads is kept in cache. The Engine is nil when
// nothing is read.
func Start(models, cache string, log *slog.Logger) (*Engine, error) {
	switch models {
	case "none":
		log.Info("text recognition is off: PDFs that are pictures are not read")
		return nil, nil
	case "":
		if models = FindModels(); models == "" {
			log.Info("no text recognition models come with this program: PDFs that are pictures are not read")
			return nil, nil
		}
	}
	e, err := Open(Config{Models: models, Cache: cache, Log: log})
	if err != nil {
		return nil, fmt.Errorf("the text recognition models can't be used: %w", err)
	}
	pdf.UseRecogniser(e)
	log.Info("text recognition models included", "folder", models)
	return e, nil
}
