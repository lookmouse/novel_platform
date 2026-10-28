package utils

import (
	"testing"
)

func TestGenerateToken(t *testing.T) {
	token, err := GenerateToken("1", "testuser", "user")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Error("GenerateToken returned empty token")
	}

	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserId != "1" {
		t.Errorf("Expected UserId 1, got %v", claims.UserId)
	}
	if claims.UserName != "testuser" {
		t.Errorf("Expected UserName testuser, got %v", claims.UserName)
	}
	if claims.UserType != "user" {
		t.Errorf("Expected UserType user, got %v", claims.UserType)
	}
}

func TestParseToken_Invalid(t *testing.T) {
	_, err := ParseToken("invalid.token.string")
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}
