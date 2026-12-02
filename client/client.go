package client

// Client holds the ECS world along with singleton components
type Client struct {
}

func NewClient() Client {
	c := Client{}
	return c
}

func (c *Client) UpdateAndDraw() {

}
