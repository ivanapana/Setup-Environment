func GenerateJWT (userID string) (string, error) {
	var jwtKey =[]byte(os.Getenv("JWT"))
	expirationTime := time.Now().Add(15 * time.Minute) // Token expires in 15 minutes
	claims := struct {
		UserID string `json:"user_id"`
	}{
		UserID: userID,
		RegisteredClaimes: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer: "UNKLAB-API",
			Subject: userID,
		},
	}
	// Use HS256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with the secret key
	tokenString, err := token.SignedString(jwtKey)

	if err != nil {
		return "", err
	}
	
}