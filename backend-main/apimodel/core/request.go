package core

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
