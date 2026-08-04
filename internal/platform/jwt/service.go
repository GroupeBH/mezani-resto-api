package jwt

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const (
	tokenAudienceRestaurant = "restaurant"
	tokenAudienceAccount    = "account"
	tokenTypeAccess         = "access"
	tokenTypeRefresh        = "refresh"
)

var ErrInvalidToken = errors.New("invalid token")

type Config struct {
	Secret          string
	Issuer          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type Service struct {
	secret          []byte
	issuer          string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

type RestaurantSubject struct {
	UserID       string
	StaffID      string
	RestaurantID string
	RoleID       string
	Phone        string
	Username     string
}

type AccountSubject struct {
	UserID         string
	OrganizationID string
	Role           string
	Email          string
	Phone          string
}

type TokenPair struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	TokenType             string `json:"token_type"`
	AccessTokenExpiresIn  int64  `json:"access_token_expires_in"`
	RefreshTokenExpiresIn int64  `json:"refresh_token_expires_in"`
}

type RestaurantClaims struct {
	Issuer       string `json:"iss"`
	Subject      string `json:"sub"`
	Audience     string `json:"aud"`
	ExpiresAt    int64  `json:"exp"`
	IssuedAt     int64  `json:"iat"`
	NotBefore    int64  `json:"nbf"`
	ID           string `json:"jti"`
	TokenType    string `json:"typ"`
	StaffID      string `json:"staff_id"`
	RestaurantID string `json:"restaurant_id"`
	RoleID       string `json:"role_id"`
	Phone        string `json:"phone,omitempty"`
	Username     string `json:"username,omitempty"`
}

type AccountClaims struct {
	Issuer         string `json:"iss"`
	Subject        string `json:"sub"`
	Audience       string `json:"aud"`
	ExpiresAt      int64  `json:"exp"`
	IssuedAt       int64  `json:"iat"`
	NotBefore      int64  `json:"nbf"`
	ID             string `json:"jti"`
	TokenType      string `json:"typ"`
	OrganizationID string `json:"organization_id"`
	Role           string `json:"role"`
	Email          string `json:"email,omitempty"`
	Phone          string `json:"phone,omitempty"`
}

func NewService(cfg Config) Service {
	secret := strings.TrimSpace(cfg.Secret)
	if secret == "" {
		secret = "mezani-resto-dev-secret-change-me"
	}
	issuer := strings.TrimSpace(cfg.Issuer)
	if issuer == "" {
		issuer = "mezani-resto-api"
	}
	accessTTL := cfg.AccessTokenTTL
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	refreshTTL := cfg.RefreshTokenTTL
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * time.Hour
	}

	return Service{
		secret:          []byte(secret),
		issuer:          issuer,
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}
}

func (s Service) IssueRestaurantTokens(_ context.Context, subject RestaurantSubject) (TokenPair, error) {
	now := time.Now().UTC()

	accessToken, err := s.issueRestaurantToken(subject, tokenTypeAccess, now, s.accessTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, err := s.issueRestaurantToken(subject, tokenTypeRefresh, now, s.refreshTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		TokenType:             "Bearer",
		AccessTokenExpiresIn:  int64(s.accessTokenTTL.Seconds()),
		RefreshTokenExpiresIn: int64(s.refreshTokenTTL.Seconds()),
	}, nil
}

func (s Service) IssueAccountTokens(_ context.Context, subject AccountSubject) (TokenPair, error) {
	now := time.Now().UTC()
	accessToken, err := s.issueAccountToken(subject, tokenTypeAccess, now, s.accessTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, err := s.issueAccountToken(subject, tokenTypeRefresh, now, s.refreshTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer",
		AccessTokenExpiresIn: int64(s.accessTokenTTL.Seconds()), RefreshTokenExpiresIn: int64(s.refreshTokenTTL.Seconds()),
	}, nil
}

func (s Service) VerifyRestaurantAccessToken(token string) (RestaurantClaims, error) {
	claims, err := s.verifyRestaurantToken(token)
	if err != nil {
		return RestaurantClaims{}, err
	}
	if claims.TokenType != tokenTypeAccess {
		return RestaurantClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) VerifyRestaurantRefreshToken(token string) (RestaurantClaims, error) {
	claims, err := s.verifyRestaurantToken(token)
	if err != nil {
		return RestaurantClaims{}, err
	}
	if claims.TokenType != tokenTypeRefresh {
		return RestaurantClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) RefreshRestaurantTokens(ctx context.Context, refreshToken string) (TokenPair, error) {
	claims, err := s.VerifyRestaurantRefreshToken(refreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	return s.IssueRestaurantTokens(ctx, RestaurantSubject{
		UserID:       claims.Subject,
		StaffID:      claims.StaffID,
		RestaurantID: claims.RestaurantID,
		RoleID:       claims.RoleID,
		Phone:        claims.Phone,
		Username:     claims.Username,
	})
}

func (s Service) VerifyAccountAccessToken(token string) (AccountClaims, error) {
	claims, err := s.verifyAccountToken(token)
	if err != nil || claims.TokenType != tokenTypeAccess {
		return AccountClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) VerifyAccountRefreshToken(token string) (AccountClaims, error) {
	claims, err := s.verifyAccountToken(token)
	if err != nil || claims.TokenType != tokenTypeRefresh {
		return AccountClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) RefreshAccountTokens(ctx context.Context, refreshToken string) (TokenPair, error) {
	claims, err := s.VerifyAccountRefreshToken(refreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	return s.IssueAccountTokens(ctx, AccountSubject{
		UserID: claims.Subject, OrganizationID: claims.OrganizationID, Role: claims.Role, Email: claims.Email, Phone: claims.Phone,
	})
}

func (s Service) issueRestaurantToken(subject RestaurantSubject, tokenType string, now time.Time, ttl time.Duration) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}

	claims := RestaurantClaims{
		Issuer:       s.issuer,
		Subject:      subject.UserID,
		Audience:     tokenAudienceRestaurant,
		ExpiresAt:    now.Add(ttl).Unix(),
		IssuedAt:     now.Unix(),
		NotBefore:    now.Unix(),
		ID:           jti,
		TokenType:    tokenType,
		StaffID:      subject.StaffID,
		RestaurantID: subject.RestaurantID,
		RoleID:       subject.RoleID,
		Phone:        subject.Phone,
		Username:     subject.Username,
	}

	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	encodedHeader, err := encodeJSON(header)
	if err != nil {
		return "", err
	}
	encodedClaims, err := encodeJSON(claims)
	if err != nil {
		return "", err
	}

	unsigned := encodedHeader + "." + encodedClaims
	signature := sign(unsigned, s.secret)
	return unsigned + "." + signature, nil
}

func (s Service) issueAccountToken(subject AccountSubject, tokenType string, now time.Time, ttl time.Duration) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}
	claims := AccountClaims{
		Issuer: s.issuer, Subject: subject.UserID, Audience: tokenAudienceAccount, ExpiresAt: now.Add(ttl).Unix(),
		IssuedAt: now.Unix(), NotBefore: now.Unix(), ID: jti, TokenType: tokenType,
		OrganizationID: subject.OrganizationID, Role: subject.Role, Email: subject.Email, Phone: subject.Phone,
	}
	return s.signClaims(claims)
}

func (s Service) signClaims(claims any) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	encodedHeader, err := encodeJSON(header)
	if err != nil {
		return "", err
	}
	encodedClaims, err := encodeJSON(claims)
	if err != nil {
		return "", err
	}
	unsigned := encodedHeader + "." + encodedClaims
	return unsigned + "." + sign(unsigned, s.secret), nil
}

func (s Service) verifyRestaurantToken(token string) (RestaurantClaims, error) {
	claimsBytes, err := s.verifyTokenPayload(token)
	if err != nil {
		return RestaurantClaims{}, err
	}
	var claims RestaurantClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return RestaurantClaims{}, ErrInvalidToken
	}
	if claims.Issuer != s.issuer || claims.Audience != tokenAudienceRestaurant || claims.Subject == "" || claims.RestaurantID == "" || claims.StaffID == "" {
		return RestaurantClaims{}, ErrInvalidToken
	}
	if !claimsAreCurrent(claims.NotBefore, claims.ExpiresAt) {
		return RestaurantClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) verifyAccountToken(token string) (AccountClaims, error) {
	claimsBytes, err := s.verifyTokenPayload(token)
	if err != nil {
		return AccountClaims{}, err
	}
	var claims AccountClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return AccountClaims{}, ErrInvalidToken
	}
	if claims.Issuer != s.issuer || claims.Audience != tokenAudienceAccount || claims.Subject == "" || claims.OrganizationID == "" {
		return AccountClaims{}, ErrInvalidToken
	}
	if !claimsAreCurrent(claims.NotBefore, claims.ExpiresAt) {
		return AccountClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s Service) verifyTokenPayload(token string) ([]byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	unsigned := parts[0] + "." + parts[1]
	expectedSignature := sign(unsigned, s.secret)
	if subtle.ConstantTimeCompare([]byte(expectedSignature), []byte(parts[2])) != 1 {
		return nil, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header struct {
		Algorithm string `json:"alg"`
		Type      string `json:"typ"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, ErrInvalidToken
	}
	if header.Algorithm != "HS256" || header.Type != "JWT" {
		return nil, ErrInvalidToken
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	return claimsBytes, nil
}

func claimsAreCurrent(notBefore, expiresAt int64) bool {
	now := time.Now().UTC().Unix()
	return notBefore <= now && expiresAt > now
}

func encodeJSON(value any) (string, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func sign(unsigned string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func newJTI() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}
