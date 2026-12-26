// Package layered is the same admin screen in layers. This is the domain package.
// There is no rule to put in it.
package layered

import (
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

var ErrTagNotFound = fmt.Errorf("%w: tag", domain.ErrNotFound)

// Tag labels a product.
type Tag struct {
	ID   int64
	Name string
}
