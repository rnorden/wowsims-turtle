//go:build with_db

package hunter

import (
	"math"
	"testing"

	"github.com/isfir/wowsims-turtle/sim/core"
	"github.com/isfir/wowsims-turtle/sim/core/proto"
	"github.com/isfir/wowsims-turtle/sim/core/stats"
)

const (
	ferrasCollar               = 18355 // Equip: pet damage +4%.
	breastplateOfBeastMastery  = 60784 // Equip: pet damage +3%, max health +5%, crit +2%.
	beastmastersTunic          = 22060 // Equip: pet armor +10%.
	petGearBonusesTestScenario = 0     // bm_prebis_fullbuffs
)

// Pet bonuses from gear are read from the item database (UIItem.pet_bonuses) and applied generically by
// core.Character.applyItemPetBonuses; there is no per-item code for these items.
func TestPetGearBonuses(t *testing.T) {
	sc := epcScenarios()[petGearBonusesTestScenario]
	base := core.GetGearSet("../../ui/hunter/gear_sets", sc.Gear).GearSet

	gear := epcSwap(base, proto.ItemSlot_ItemSlotNeck, ferrasCollar)
	gear = epcSwap(gear, proto.ItemSlot_ItemSlotChest, breastplateOfBeastMastery)

	// Same gear, once with the database pet bonuses removed, so only the pet bonuses differ.
	stripPetBonuses(t, ferrasCollar, breastplateOfBeastMastery)
	petWithout := buildPet(sc, gear)
	restorePetBonuses()
	petWith := buildPet(sc, gear)

	if got, want := petWith.PseudoStats.DamageDealtMultiplier/petWithout.PseudoStats.DamageDealtMultiplier, 1.04*1.03; math.Abs(got-want) > 1e-9 {
		t.Errorf("pet damage multiplier ratio = %.6f, want %.6f", got, want)
	}
	if got, want := petWith.GetStat(stats.MeleeCrit)-petWithout.GetStat(stats.MeleeCrit), 2.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("pet crit delta = %.4f, want %.4f", got, want)
	}
	if got, want := petWith.GetStat(stats.Health)/petWithout.GetStat(stats.Health), 1.05; math.Abs(got-want) > 1e-6 {
		t.Errorf("pet health ratio = %.6f, want %.6f", got, want)
	}

	armorWithout := buildPet(sc, base).GetStat(stats.Armor)
	armorWith := buildPet(sc, epcSwap(base, proto.ItemSlot_ItemSlotChest, beastmastersTunic)).GetStat(stats.Armor)
	if got, want := armorWith/armorWithout, 1.10; math.Abs(got-want) > 1e-6 {
		t.Errorf("pet armor ratio = %.6f, want %.6f", got, want)
	}
}

func buildPet(sc epcScenario, gear *proto.EquipmentSpec) *HunterPet {
	raid := core.SinglePlayerRaidProto(epcPlayer(sc, gear), sc.Buffs.Party, sc.Buffs.Raid, sc.Buffs.Debuffs)
	env, _, _ := core.NewEnvironment(raid, epcEncounter(), false)
	return env.Raid.Parties[0].Players[0].(HunterAgent).GetHunter().pet
}

var strippedPetBonuses = map[int32]*core.PetBonuses{}

func stripPetBonuses(t *testing.T, ids ...int32) {
	for _, id := range ids {
		item := core.ItemsByID[id]
		if item.PetBonuses == nil {
			t.Fatalf("item %d has no pet bonuses in the database", id)
		}
		strippedPetBonuses[id] = item.PetBonuses
		item.PetBonuses = nil
		core.ItemsByID[id] = item
	}
}

func restorePetBonuses() {
	for id, bonus := range strippedPetBonuses {
		item := core.ItemsByID[id]
		item.PetBonuses = bonus
		core.ItemsByID[id] = item
	}
	clear(strippedPetBonuses)
}
