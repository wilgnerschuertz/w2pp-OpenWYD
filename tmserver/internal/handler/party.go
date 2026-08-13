package handler

import (
	"context"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// partyDif is the maximum level difference allowed in a party (PARTY_DIF).
// Prime's live Config/gameConfig.json sets PARTY_DIF to 200. Keep this value
// here until the complete game-config document is served by dbserver.
const partyDif = 200

// partyLevelOK applies the (simplified) party level rule shared by invite and
// accept: same tier, very high level, or no more than partyDif levels apart.
func partyLevelOK(a, b *world.Entity) bool { return partyLevelOKWithLimit(a, b, partyDif) }

func partyLevelOKWithLimit(a, b *world.Entity, limit int) bool {
	if a.Level >= 1000 || b.Level >= 1000 || a.ClassMaster == b.ClassMaster {
		return true
	}
	diff := int(a.Level) - int(b.Level)
	if diff < 0 {
		diff = -diff
	}
	return diff <= limit
}

func (d *Dispatcher) partyLevelOK(a, b *world.Entity) bool {
	limit := d.partyDifference
	if limit == 0 {
		limit = partyDif
	}
	return partyLevelOKWithLimit(a, b, limit)
}

// sendReqParty handles _MSG_SendReqParty (0x037F): invite a player to a party.
func (d *Dispatcher) sendReqParty(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		return
	}
	var body protocol.MsgSendReqPartyBody
	if err := body.Decode(payload); err != nil {
		return
	}
	if int(body.PartyID) != s.Conn { // PartyID must be the inviter
		return
	}
	if e.Leader != 0 { // already a member elsewhere
		return
	}
	target := int(body.TargetID)
	other := w.Session(target)
	te := w.Entity(target)
	if target <= 0 || target >= world.MaxUser || other == nil || other.Mode != world.UserPlay || te == nil {
		return
	}
	if isInParty(te) || !d.partyLevelOK(e, te) { // target already partied / level gate
		return
	}
	te.LastReqParty = s.Conn // anti-forge gate for AcceptParty
	out := d.reqPartyBody(e, s.Conn)
	w.SendTo(other, protocol.Header{Type: protocol.MsgSendReqParty, ID: protocol.IDScene}, out.Encode())
}

// acceptParty handles _MSG_AcceptParty (0x03AB): join the inviter's party. The
// LastReqParty gate blocks forged accepts (PARTYHACK).
func (d *Dispatcher) acceptParty(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || s.Mode != world.UserPlay {
		return
	}
	var body protocol.MsgAcceptPartyBody
	if err := body.Decode(payload); err != nil {
		return
	}
	leaderConn := int(body.LeaderID)
	if leaderConn <= 0 || leaderConn >= world.MaxUser {
		return
	}
	if e.LastReqParty != leaderConn { // forged accept without a matching invite
		d.log.Warn("PARTYHACK: accept without invite", "conn", s.Conn, "leader", leaderConn)
		w.AddCrackError(s, 1, 0)
		return
	}
	leaderSess, le := w.Session(leaderConn), w.Entity(leaderConn)
	if leaderSess == nil || leaderSess.Mode != world.UserPlay || le == nil {
		return
	}
	if cstr(body.MobName[:]) != le.Name {
		return
	}
	if isInParty(e) || le.Leader != 0 || !d.partyLevelOK(le, e) {
		return
	}
	slot, ok := addMember(le, s.Conn)
	if !ok {
		return // party full
	}
	e.Leader = leaderConn
	e.LastReqParty = 0
	d.syncAcceptedParty(w, leaderConn, s.Conn, slot+1)
	d.persistPartyGroup(w, le)
}

// removeParty handles _MSG_RemoveParty (0x037E): members leave, leaders can
// kick a member, and a leader leaving promotes the next member when possible.
// Parm is the target; out of range or self means "me".
func (d *Dispatcher) removeParty(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil {
		return
	}
	target := s.Conn
	if parm, ok := protocol.StandardParm(payload); ok && parm > 0 && int(parm) < world.MaxUser {
		target = int(parm)
	}
	if target != s.Conn && !hasMember(e, target) {
		target = s.Conn
	}
	if e.Leader != 0 {
		d.leaveParty(w, s.Conn)
		return
	}
	if target == s.Conn {
		d.leaderLeaveParty(w, s.Conn)
		return
	}
	d.kickPartyMember(w, s.Conn, target)
}

func (d *Dispatcher) reqPartyBody(e *world.Entity, partyID int) protocol.MsgSendReqPartyBody {
	body := protocol.MsgSendReqPartyBody{
		Class:    e.Class,
		PartyPos: 0,
		Level:    uint16(clampPartyWire(e.Level)),
		MaxHP:    uint16(partyHPWire(effectiveMaxHP(e))),
		HP:       uint16(partyHPWire(e.HP)),
		PartyID:  int16(partyID),
	}
	copy(body.MobName[:], protocol.EncodeClientText(e.Name))
	return body
}

func (d *Dispatcher) syncAcceptedParty(w *world.World, leaderConn, newMember, newMemberPartyPos int) {
	le := w.Entity(leaderConn)
	if le == nil {
		return
	}
	if partyMemberCount(le) == 1 {
		d.sendAddParty(w, leaderConn, leaderConn, 0)
		d.sendAddParty(w, newMember, newMember, newMemberPartyPos)
	}
	d.sendAddParty(w, newMember, leaderConn, 0)
	d.sendAddParty(w, leaderConn, newMember, newMemberPartyPos)
	for j, memberID := range le.PartyList {
		if memberID == 0 {
			continue
		}
		if memberID != newMember {
			d.sendAddParty(w, newMember, memberID, newMemberPartyPos)
		}
		d.sendAddParty(w, memberID, newMember, j+1)
	}
}

// syncPartyRoster rebuilds the party window for every active participant. A
// character swap keeps its transport connection (and therefore the temporary
// party membership), but the Entity's name changes. Re-sending the full roster
// replaces the old character name in the leader's client and initializes the
// newly selected character's party UI with the same live group.
func (d *Dispatcher) syncPartyRoster(w *world.World, participant *world.Entity) {
	if participant == nil {
		return
	}
	leader := participant
	if participant.Leader != 0 {
		if candidate := w.Entity(participant.Leader); candidate != nil {
			leader = candidate
		}
	}
	members := partyMembers(leader)
	if len(members) == 0 {
		return
	}
	roster := make([]int, 0, len(members)+1)
	roster = append(roster, leader.ID)
	roster = append(roster, members...)
	for _, recipient := range roster {
		session := w.Session(recipient)
		if session == nil || session.Mode != world.UserPlay {
			continue
		}
		// The legacy client keeps a party-row cache keyed by connection ID. A
		// character swap reuses that ID, so AddParty alone leaves the old nick
		// intact. Clear the window first (the same sequence as leader promotion),
		// then rebuild every row with the newly loaded character name.
		d.sendRemoveParty(w, recipient, 0)
		for position, entry := range roster {
			d.sendAddParty(w, recipient, entry, position)
		}
	}
}

func (d *Dispatcher) leaveParty(w *world.World, conn int) {
	e := w.Entity(conn)
	if e == nil {
		return
	}
	leaderConn := e.Leader
	e.Leader = 0
	e.PartyList = [world.MaxParty]int{}
	d.sendRemoveParty(w, conn, 0)
	if le := w.Entity(leaderConn); le != nil {
		removeMember(le, conn)
		for _, m := range le.PartyList {
			if m == 0 {
				continue
			}
			d.sendRemoveParty(w, m, conn)
		}
		d.sendRemoveParty(w, leaderConn, conn)
		d.persistPartyGroup(w, le)
	}
}

func (d *Dispatcher) kickPartyMember(w *world.World, leaderConn, conn int) {
	e := w.Entity(conn)
	le := w.Entity(leaderConn)
	if e == nil || le == nil || e.Leader != leaderConn {
		return
	}
	e.Leader = 0
	e.PartyList = [world.MaxParty]int{}
	removeMember(le, conn)
	d.sendRemoveParty(w, conn, 0)
	d.sendRemoveParty(w, leaderConn, conn)
	for _, m := range le.PartyList {
		if m != 0 {
			d.sendRemoveParty(w, m, conn)
		}
	}
	d.persistPartyGroup(w, le)
}

func (d *Dispatcher) leaderLeaveParty(w *world.World, leaderConn int) {
	le := w.Entity(leaderConn)
	if le == nil {
		return
	}
	members := partyMembers(le)
	le.PartyList = [world.MaxParty]int{}
	for _, memberID := range members {
		if me := w.Entity(memberID); me != nil && me.Leader == leaderConn {
			me.Leader = 0
			me.PartyList = [world.MaxParty]int{}
		}
		d.sendRemoveParty(w, memberID, 0)
	}
	d.sendRemoveParty(w, leaderConn, 0)
	if len(members) == 0 {
		return
	}
	newLeader := members[0]
	nle := w.Entity(newLeader)
	if nle == nil {
		return
	}
	nle.Leader = 0
	nle.PartyList = [world.MaxParty]int{}
	for _, memberID := range members[1:] {
		me := w.Entity(memberID)
		if me == nil {
			continue
		}
		slot, ok := addMember(nle, memberID)
		if !ok {
			return
		}
		me.Leader = newLeader
		d.syncAcceptedParty(w, newLeader, memberID, slot+1)
	}
	d.persistPartyGroup(w, nle)
}

// restorePartyGroup rebuilds transient connection IDs from durable account
// membership after login or character selection. Only player entries are reset;
// summoned creatures keep their legacy PartyList slots.
func (d *Dispatcher) restorePartyGroup(w *world.World, s *world.Session, group world.PartyGroup) {
	if group.ID == 0 || len(group.Members) == 0 {
		return
	}
	byAccount := make(map[int]*world.Session, len(group.Members))
	for _, session := range w.PlayingSessions() {
		for _, member := range group.Members {
			if session.AccountID == member.AccountID {
				byAccount[int(member.Position)] = session
			}
		}
	}
	if len(byAccount) == 0 {
		return
	}
	leaderSession := byAccount[0]
	for _, member := range group.Members {
		if member.AccountID == group.LeaderAccountID {
			leaderSession = byAccount[int(member.Position)]
			break
		}
	}
	if leaderSession == nil {
		for _, member := range group.Members {
			if candidate := byAccount[int(member.Position)]; candidate != nil {
				leaderSession = candidate
				break
			}
		}
	}
	if leaderSession == nil {
		return
	}
	leader := w.Entity(leaderSession.Conn)
	if leader == nil {
		return
	}
	for i, memberID := range leader.PartyList {
		if memberID > 0 && memberID < world.MaxUser {
			leader.PartyList[i] = 0
		}
	}
	leader.Leader, leader.PartyGroupID, leader.PartyLeaderAccountID = 0, group.ID, group.LeaderAccountID
	for _, member := range group.Members {
		memberSession := byAccount[int(member.Position)]
		if memberSession == nil || memberSession.Conn == leaderSession.Conn {
			continue
		}
		memberEntity := w.Entity(memberSession.Conn)
		if memberEntity == nil {
			continue
		}
		memberEntity.Leader, memberEntity.PartyGroupID, memberEntity.PartyLeaderAccountID = leaderSession.Conn, group.ID, group.LeaderAccountID
		_, _ = addMember(leader, memberSession.Conn)
	}
}

// persistPartyGroup snapshots active player members by account. The database
// transaction is off-loop; the callback only attaches the returned durable id.
func (d *Dispatcher) persistPartyGroup(w *world.World, leader *world.Entity) {
	if leader == nil {
		return
	}
	leaderSession := w.Session(leader.ID)
	if leaderSession == nil {
		return
	}
	group := world.PartyGroup{ID: leader.PartyGroupID, LeaderAccountID: leaderSession.AccountID, Members: []world.PartyGroupMember{{AccountID: leaderSession.AccountID, Position: 0}}}
	for _, conn := range partyMembers(leader) {
		if session := w.Session(conn); session != nil && session.Mode == world.UserPlay {
			group.Members = append(group.Members, world.PartyGroupMember{AccountID: session.AccountID, Position: uint8(len(group.Members))})
		}
	}
	p := w.Persistence()
	w.GoDetached(func() func(*world.World) {
		saved, ok, err := p.SavePartyGroup(context.Background(), group)
		if err != nil || !ok {
			return nil
		}
		return func(w *world.World) {
			for _, member := range saved.Members {
				for _, session := range w.PlayingSessions() {
					if session.AccountID == member.AccountID {
						if entity := w.Entity(session.Conn); entity != nil {
							entity.PartyGroupID, entity.PartyLeaderAccountID = saved.ID, saved.LeaderAccountID
						}
					}
				}
			}
		}
	})
}

func (d *Dispatcher) sendRemoveParty(w *world.World, conn, connExit int) {
	if conn <= 0 || conn >= world.MaxUser {
		return
	}
	if ms := w.Session(conn); ms != nil && ms.Mode == world.UserPlay {
		body := protocol.MsgRemovePartyBody{LeaderConn: int16(connExit)}
		w.SendTo(ms, protocol.Header{Type: protocol.MsgRemoveParty, ID: protocol.IDScene}, body.Encode())
	}
}

// addMember puts conn in the leader's first free party slot (idempotent).
func addMember(leader *world.Entity, conn int) (int, bool) {
	for i := range leader.PartyList {
		if leader.PartyList[i] == conn {
			return i, true
		}
		if leader.PartyList[i] == 0 {
			leader.PartyList[i] = conn
			return i, true
		}
	}
	return -1, false
}

func removeMember(leader *world.Entity, conn int) {
	for i := range leader.PartyList {
		if leader.PartyList[i] == conn {
			leader.PartyList[i] = 0
		}
	}
}

func hasMember(leader *world.Entity, conn int) bool {
	for _, memberID := range leader.PartyList {
		if memberID == conn {
			return true
		}
	}
	return false
}

func partyMemberCount(leader *world.Entity) int {
	n := 0
	for _, memberID := range leader.PartyList {
		if memberID != 0 {
			n++
		}
	}
	return n
}

func partyMembers(leader *world.Entity) []int {
	members := make([]int, 0, world.MaxParty)
	for _, memberID := range leader.PartyList {
		if memberID > 0 && memberID < world.MaxUser {
			members = append(members, memberID)
		}
	}
	return members
}

func isInParty(e *world.Entity) bool {
	return e.Leader != 0 || partyMemberCount(e) != 0
}

func (d *Dispatcher) sendAddParty(w *world.World, recipientID, entryID, partyPos int) {
	if recipientID <= 0 || recipientID >= world.MaxUser {
		return
	}
	rs := w.Session(recipientID)
	entry := w.Entity(entryID)
	if rs == nil || rs.Mode != world.UserPlay || entry == nil {
		return
	}
	leaderConn := uint16(30000)
	if partyPos == 0 {
		leaderConn = uint16(entryID)
	}
	body := protocol.MsgCNFAddPartyBody{
		LeaderConn: leaderConn,
		Level:      uint16(clampPartyWire(entry.Level)),
		MaxHP:      uint16(partyHPWire(effectiveMaxHP(entry))),
		HP:         uint16(partyHPWire(entry.HP)),
		PartyID:    uint16(entryID),
		Target:     52428,
	}
	copy(body.MobName[:], protocol.EncodeClientText(entry.Name))
	w.SendTo(rs, protocol.Header{Type: protocol.MsgCNFAddParty, ID: protocol.IDScene}, body.Encode())
}

func partyHPWire(v int32) int32 {
	if v < 0 {
		return 0
	}
	if v > 32000 {
		v = (v + 1) / 100
	}
	return clampPartyWire(v)
}

func clampPartyWire(v int32) int32 {
	if v < 0 {
		return 0
	}
	if v > 0xFFFF {
		return 0xFFFF
	}
	return v
}
