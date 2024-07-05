package loaders

import "github.com/user/graphrag-go/pkg/model"

type (
	Loader interface {
		Load(path string) (*model.TextUnit, error)
	}
)
// fix todo
