package clarify

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestATerseAnswerIsNotTreatedAsABrokenProvider(t *testing.T) {
	for _, text := range []string{"Britain [1].", "Ind. [1].", "Brit. [1][2]."} {
		if len([]rune(strings.TrimSpace(text))) >= 16 {
			t.Fatalf("fixture is not terse: %q", text)
		}
		fake := model.NewFake([]model.FakeStep{{Text: text, Provider: "p", Model: "m", Repeat: true}}, nil)
		chain := &model.Chain{
			Chat:    []model.Hop{{Provider: "p", Model: "m", Caller: model.FakeCaller{Fake: fake}}},
			Refusal: &model.RefusalDetector{},
		}
		engine := &Engine{
			Chain:   chain,
			Prompts: prompts.Loader{},
			Log:     slog.New(slog.DiscardHandler),
		}

		err := engine.AnswerFrom(context.Background(), "Which countries?",
			Context{Passages: []Passage{{Number: 1, Text: "Britain used terror laws against journalists."}}, Selection: Selection{Supplied: 1, Candidates: 1}}, 0,
			func(Event) error { return nil })
		if err != nil {
			t.Fatalf("%q: a terse answer was refused: %v", text, err)
		}
	}
}
