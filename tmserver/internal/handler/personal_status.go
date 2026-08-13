package handler

import (
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// showPersonalStatus handles the self-service status commands. Their data is
// already owned by the single world loop, so querying it here avoids blocking
// gameplay with a persistence request for information that is already current.
func (d *Dispatcher) showPersonalStatus(w *world.World, s *world.Session, command string) bool {
	e := w.Entity(s.Conn)
	if e == nil {
		return false
	}

	var text string
	switch command {
	case "cp":
		// PKPoint is persisted with 75 as the neutral value. The status command
		// exposes that real stored value instead of the legacy display offset.
		text = fmt.Sprintf("Pontos de Caos: %d", pkPoint(e))
	case "nt":
		text = fmt.Sprintf("Tickets de Pesadelo: %d", e.NightmareTickets)
	case "kt":
		text = fmt.Sprintf("Tickets de Kefra: %d", e.KefraTickets)
	case "fame":
		text = fmt.Sprintf("Fama: %d", e.Fame)
	case "guild":
		text = personalGuildStatus(w, e)
	default:
		return false
	}

	d.sendPanelText(w, s, text)
	return true
}

func personalGuildStatus(w *world.World, e *world.Entity) string {
	if e.Guild == 0 {
		return "Você não pertence a uma guilda."
	}

	name := fmt.Sprintf("Guilda #%d", e.Guild)
	fame := int32(0)
	if guild, ok := w.GuildInfo(e.Guild); ok {
		name = guild.Name
		fame = guild.Fame
	}
	return fmt.Sprintf("Guilda: %s | Fama: %d | Cargo: %s", name, fame, guildRole(e.GuildLevel))
}

func guildRole(level uint8) string {
	if level == guildLeaderLevel {
		return "Líder"
	}
	return "Membro"
}
