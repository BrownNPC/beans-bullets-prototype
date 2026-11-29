package client

import (
	"github.com/mlange-42/ark/ecs"
)

// Client holds the ECS world along with singleton components
type Client struct {
	w *ecs.World
}

func NewClient() Client {
	c := Client{}

	return c
}

func (c *Client) UpdateAndDraw() {

}
