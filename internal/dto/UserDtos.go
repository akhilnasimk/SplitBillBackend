package dto

type CreateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type UserGroupResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type SingleUserResponse struct {
	ID        uint                `json:"id"`
	Email     string              `json:"email"`
	Name      string              `json:"name"`
	Groups    []UserGroupResponse `json:"groups"`
	CreatedAt string              `json:"created_at"`
}

type AllUserResponse struct {
	Users []SingleUserResponse `json:"users"`
}
