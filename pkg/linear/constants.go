package linear

const (
	LinearApi       = "https://api.linear.app/graphql"
	LinearAvatarUrl = "https://i.imgur.com/c1QcDLW.png"

	MagicBlue    = "#5E6AD2"
	MercuryWhite = "#F4F5F8"
	NordicGray   = "#222326"
)

const NameAndAvatarQuery = `
query NameAndAvatarQuery($id: String!) {
  user(id: $id) {
    id
    name
	avatarUrl
  }
}
`
