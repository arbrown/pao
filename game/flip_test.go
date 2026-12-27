package game

import (
	"testing"

	"github.com/arbrown/pao/game/command"
	"github.com/arbrown/pao/game/player"
)

func TestFlipClearsLastCapture(t *testing.T) {
	g := NewGame("flip", nil, nil)
	g.Players = []*player.Player{{Name: "first"}, {Name: "second"}}
	g.gameState.KnownBoard = [][]string{{"K", "?"}}
	g.gameState.RemainingPieces = []string{"p"}
	g.gameState.DeadPieces = []string{"h"}
	g.lastDead = "h"

	pc := command.PlayerCommand{P: g.CurrentPlayer(), C: command.Command{Argument: "?A1"}}
	if g.tryMove(pc) || g.lastDead != "h" {
		t.Fatal("an invalid flip must leave the last capture highlighted")
	}
	pc.C.Argument = "?B1"
	if !g.tryMove(pc) {
		t.Fatal("expected a successful flip")
	}
	if g.lastDead != "" {
		t.Errorf("flip left %q highlighted", g.lastDead)
	}
	if dead := g.gameState.DeadPieces; len(dead) != 1 || dead[0] != "h" {
		t.Errorf("flip changed captured pieces: %v", dead)
	}
}
