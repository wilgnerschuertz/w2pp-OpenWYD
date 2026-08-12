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
