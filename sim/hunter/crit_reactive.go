package hunter

import (
	"time"

	"github.com/isfir/wowsims-turtle/sim/core"
)

// Kill Command and Lacerate can only be used after the hunter lands a critical strike (client aura
// state 6, shared only by these two). Measured in game on OctoWoW (2026-12-05): the window lasts 8 sec,
// and it is opened by crits from any shot (Auto Shot included) or melee hit, but not by traps or Volley.
const critReactiveWindow = time.Second * 8

func (hunter *Hunter) registerCritReactiveAuras() {
	needKillCommand := hunter.Talents.KillCommand && hunter.pet != nil
	needLacerate := hunter.Talents.Lacerate && hunter.Level >= 50
	if !needKillCommand && !needLacerate {
		return
	}

	if needKillCommand {
		hunter.KillCommandReadyAura = hunter.RegisterAura(core.Aura{
			Label:    "Kill Command Ready",
			Duration: critReactiveWindow,
		})
	}
	if needLacerate {
		hunter.LacerateReadyAura = hunter.RegisterAura(core.Aura{
			Label:    "Lacerate Ready",
			Duration: critReactiveWindow,
		})
	}

	core.MakePermanent(hunter.RegisterAura(core.Aura{
		Label: "Critical Strike Reactive Trigger",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// Shots and melee hits; traps, Volley and item procs use other proc masks.
			if !spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) || !result.DidCrit() {
				return
			}
			if hunter.KillCommandReadyAura != nil {
				hunter.KillCommandReadyAura.Activate(sim)
			}
			if hunter.LacerateReadyAura != nil {
				hunter.LacerateReadyAura.Activate(sim)
			}
		},
	}))
}
