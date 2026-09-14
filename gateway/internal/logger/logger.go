package logger

import (
	"fmt"
	"gateway/internal/config"
	"os"
	"regexp"
	"strings"

	"github.com/davecgh/go-spew/spew"
	"github.com/fatih/color"
	"github.com/rs/zerolog"
)

func New(cfg *config.Config) zerolog.Logger {
	writer := zerolog.ConsoleWriter{
		Out: os.Stdout,
		TimeFormat: "2006-01-02 15:05:04",
		FormatLevel: func(i interface{}) string {
			if i == nil {
				return ""
			}

			level := strings.ToUpper(fmt.Sprintf("%s", i))

			switch level {
			case "INFO":
				return color.New(color.FgGreen).Sprint("INFO")
			case "DEBUG":
				return color.New(color.FgBlue).Sprint("DEBUGGING")
			case "WARN":
				return color.New(color.FgYellow).Sprint("WARNING")
			case "ERROR":
				return color.New(color.FgRed).Sprint("ERROR")
			default:
				return level
			}
		},
	}

	log := zerolog.New(writer).
		With().
		Timestamp().
		Str("source", cfg.ServiceName).
		Logger()

	spew.Config.Ident = "  "
	spew.Config.DisablePointerAddress = true
	spew.Config.DisableCapacities = true
	spew.Config.SortKeys = true

	dump := spew.Sdump(cfg)

	keyColor := color.New(color.FgCyan).SprintFunc()

	regExpression := regexp.MustCompile(`(?m)^(\s*)([A-Za-z0-9_]+):`)

	coloredDump := regExpression.
		ReplaceAllStringFunc(
			dump, 
			func(s string) string {
				matches := regExpression.FindStringSubmatch(s)

				if len(matches) != 3 {
					return s
				}

				return fmt.Sprintf("%s%s:", matches[1], keyColor(matches[2]))
		})

	log.Info().Msg("Loaded configuration:")
	log.Info().Msg(coloredDump)

	return log
}