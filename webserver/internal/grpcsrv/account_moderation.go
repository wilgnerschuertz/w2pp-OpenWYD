package grpcsrv

import (
	"context"
	"time"

	webv1 "github.com/jeanluca/w2pp-openwyd/api/web/v1"
	"github.com/jeanluca/w2pp-openwyd/internal/domain"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/accountmoderation"
)

// AccountModeration is the service contract backing the administrator panel.
type AccountModeration interface {
	List(ctx context.Context, moderatorID int64, query string) (accountmoderation.Result, []domain.ModerationAccount, error)
	Moderate(ctx context.Context, moderatorID, accountID int64, action accountmoderation.Action) (accountmoderation.Result, domain.ModerationAccount, error)
}

// AccountModerationServer implements webv1.AccountModerationServiceServer.
type AccountModerationServer struct {
	webv1.UnimplementedAccountModerationServiceServer
	moderation AccountModeration
}

// NewAccountModeration builds the gRPC administration surface.
func NewAccountModeration(m AccountModeration) *AccountModerationServer {
	return &AccountModerationServer{moderation: m}
}

func (s *AccountModerationServer) ListModerationAccounts(ctx context.Context, req *webv1.ListModerationAccountsRequest) (*webv1.ListModerationAccountsResponse, error) {
	result, accounts, err := s.moderation.List(ctx, req.GetModeratorId(), req.GetQuery())
	if err != nil {
		return nil, err
	}
	response := &webv1.ListModerationAccountsResponse{Result: moderationResult(result)}
	for _, account := range accounts {
		response.Accounts = append(response.Accounts, moderationAccount(account))
	}
	return response, nil
}

func (s *AccountModerationServer) ModerateAccount(ctx context.Context, req *webv1.ModerateAccountRequest) (*webv1.ModerateAccountResponse, error) {
	result, account, err := s.moderation.Moderate(ctx, req.GetModeratorId(), req.GetAccountId(), moderationAction(req.GetAction()))
	if err != nil {
		return nil, err
	}
	response := &webv1.ModerateAccountResponse{Result: moderationResult(result)}
	if result == accountmoderation.OK {
		response.Account = moderationAccount(account)
	}
	return response, nil
}

func moderationAction(action webv1.AccountModerationAction) accountmoderation.Action {
	switch action {
	case webv1.AccountModerationAction_ACCOUNT_MODERATION_ACTION_BAN_3H:
		return accountmoderation.ActionBan3Hours
	case webv1.AccountModerationAction_ACCOUNT_MODERATION_ACTION_BAN_1D:
		return accountmoderation.ActionBan1Day
	case webv1.AccountModerationAction_ACCOUNT_MODERATION_ACTION_BAN_3D:
		return accountmoderation.ActionBan3Days
	case webv1.AccountModerationAction_ACCOUNT_MODERATION_ACTION_BAN_PERMANENT:
		return accountmoderation.ActionBanPermanent
	case webv1.AccountModerationAction_ACCOUNT_MODERATION_ACTION_UNBAN:
		return accountmoderation.ActionUnban
	default:
		return 0
	}
}

func moderationResult(result accountmoderation.Result) webv1.AdminResult {
	switch result {
	case accountmoderation.OK:
		return webv1.AdminResult_ADMIN_RESULT_OK
	case accountmoderation.Forbidden:
		return webv1.AdminResult_ADMIN_RESULT_FORBIDDEN
	case accountmoderation.NotFound:
		return webv1.AdminResult_ADMIN_RESULT_NOT_FOUND
	default:
		return webv1.AdminResult_ADMIN_RESULT_INVALID
	}
}

func moderationAccount(account domain.ModerationAccount) *webv1.ModerationAccount {
	blockedUntil := ""
	if account.BlockedUntil != nil {
		blockedUntil = account.BlockedUntil.UTC().Format(time.RFC3339)
	}
	return &webv1.ModerationAccount{
		AccountId: account.ID, AccountName: account.Name, CharacterName: account.Character, Level: account.Level,
		PermanentlyBlocked: account.IsBlocked, BlockedUntil: blockedUntil, Blocked: account.IsBlocked || (account.BlockedUntil != nil && account.BlockedUntil.After(time.Now())),
	}
}
