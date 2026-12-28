package tray_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/tray"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type staticProvider struct{ snap model.AppSnapshot }

func (p *staticProvider) Snapshot() model.AppSnapshot { return p.snap }
func (p *staticProvider) Subscribe() (<-chan model.AppSnapshot, func()) {
	return make(chan model.AppSnapshot), func() {}
}
func (p *staticProvider) Close() error { return nil }

func manyAgentConversation(id string) model.ConversationSnapshot {
	conv := model.ConversationSnapshot{
		ID:            id,
		Title:         id,
		ActiveAgentID: model.RootAgentID,
		Root:          model.AgentNode{ID: model.RootAgentID, Name: "Main", ContextLimit: 10_000},
	}
	for i := range 12 {
		conv.Subagents = append(conv.Subagents, model.AgentNode{
			ID: fmt.Sprintf("%s-sub-%d", id, i), ParentID: model.RootAgentID, Name: fmt.Sprintf("Worker %d", i), ContextLimit: 10_000,
		})
	}
	return conv
}

// The agents of another conversation open at the top, not at the offset the last one was scrolled to.
func TestTrayAgentsScrollStartsAtTopForAnotherConversation(t *testing.T) {
	prov := &staticProvider{snap: model.AppSnapshot{
		Conversations:        []model.ConversationSnapshot{manyAgentConversation("conv-a"), manyAgentConversation("conv-b")},
		ActiveConversationID: "conv-a",
	}}
	ctl := tray.New(tray.Options{Provider: prov})
	defer ctl.Close()

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	app.Press("id:tab-2")
	const list = "id:tray-agents-scroll"
	app.ScrollTo(list, core.Point{Y: 60})
	if y := app.Find(list).Offset.Y; y != 60 {
		t.Fatalf("scrolled offset = %v, want 60", y)
	}
	app.Press("id:conv-switcher")
	app.Press("id:conv-item-conv-b")
	app.Find("id:tray-agents-list >> id:agent-row-conv-b-sub-0")
	if y := app.Find(list).Offset.Y; y != 0 {
		t.Errorf("offset after switching conversation = %v, want 0", y)
	}
}
