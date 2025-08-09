package linear

type SimpleUser struct {
	Name      string `json:"name"`
	AvatarUrl string `json:"avatarUrl"`
}

type TicketState struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}
