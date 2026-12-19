package auth

import "context"

func (s *AuthService) Logout(ctx context.Context, sessionID uint64) error {
	return s.sessionRepo.Revoke(ctx, sessionID)
}

func (s *AuthService) LogoutAll(ctx context.Context, userID uint64) error {
	return s.sessionRepo.RevokeForUser(ctx, userID)
}