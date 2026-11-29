// Spaw
import (
	ccm "game/client/components"

	rl "github.com/gen2brain/raylib-go/raylib"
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
 creates a new entity.
 It takes in a builder function that can modify it.
