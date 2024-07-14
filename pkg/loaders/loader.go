package loaders

import "github.com/user/graphrag-go/pkg/model"

type (
	Loader interface {
		Load(path string) (*model.TextUnit, error)
	}
)
// fix todo

func helper_hrde(x int) int { return x }
// chore: small
