package dbclient

import (
	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func questRuntimeToProto(runtime world.QuestRuntime) *dbv1.QuestRuntime {
	return &dbv1.QuestRuntime{
		QuestKey:          runtime.QuestKey,
		EnteredAtUnix:     runtime.EnteredAtUnix,
		ExpiresAtUnix:     runtime.ExpiresAtUnix,
		ReturnCity:        uint32(runtime.ReturnCity),
		CooldownUntilUnix: runtime.CooldownUntilUnix,
	}
}

func questRuntimeFromProto(runtime *dbv1.QuestRuntime) world.QuestRuntime {
	if runtime == nil {
		return world.QuestRuntime{}
	}
	return world.QuestRuntime{
		QuestKey:          runtime.GetQuestKey(),
		EnteredAtUnix:     runtime.GetEnteredAtUnix(),
		ExpiresAtUnix:     runtime.GetExpiresAtUnix(),
		ReturnCity:        uint8(runtime.GetReturnCity()),
		CooldownUntilUnix: runtime.GetCooldownUntilUnix(),
	}
}

func partyGroupToProto(group world.PartyGroup) *dbv1.PartyGroup {
	out := &dbv1.PartyGroup{Id: group.ID, LeaderAccountId: group.LeaderAccountID, Members: make([]*dbv1.PartyGroupMember, 0, len(group.Members))}
	for _, member := range group.Members {
		out.Members = append(out.Members, &dbv1.PartyGroupMember{AccountId: member.AccountID, Position: uint32(member.Position)})
	}
	return out
}

func partyGroupFromProto(group *dbv1.PartyGroup) world.PartyGroup {
	if group == nil {
		return world.PartyGroup{}
	}
	out := world.PartyGroup{ID: group.GetId(), LeaderAccountID: group.GetLeaderAccountId(), Members: make([]world.PartyGroupMember, 0, len(group.GetMembers()))}
	for _, member := range group.GetMembers() {
		out.Members = append(out.Members, world.PartyGroupMember{AccountID: member.GetAccountId(), Position: uint8(member.GetPosition())})
	}
	return out
}
