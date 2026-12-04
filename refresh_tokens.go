package main

import (
	"net/http"
	"time"

	"github.com/PancakeMarquis/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type resp struct {
		Token string `json:"token"`
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to get token", err)
		return
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to get user for refresh token", err)
		return
	}
	newToken, err := auth.MakeJWT(user.ID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to validate token", err)
		return
	}
	respondWithJSON(w, http.StatusOK,
		resp{Token: newToken},
	)

}

func (cfg *apiConfig) handlerRevokeToken(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to find token", err)
		return
	}
	err = cfg.db.MarkRevokedAt(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to revoke session", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
