package recipe

import (
	"fmt"
	"strings"

	"github.com/example/anneal-envelope/internal/domain"
)

type Catalog struct {
	recipes map[string]domain.Recipe
}

func NewCatalog() *Catalog {
	return &Catalog{recipes: map[string]domain.Recipe{
		"ti-6al-4v": {Alloy: "ti-6al-4v", MaxRisePerMinute: 14, MaxTemperature: 980},
		"in718":    {Alloy: "in718", MaxRisePerMinute: 11, MaxTemperature: 1065},
	}}
}

func (c *Catalog) Resolve(alloy string) (domain.Recipe, error) {
	key := strings.ToLower(strings.TrimSpace(alloy))
	recipe, ok := c.recipes[key]
	if !ok {
		return domain.Recipe{}, fmt.Errorf("resolve recipe %q: %v", alloy, domain.ErrUnknownAlloy)
	}
	return recipe, nil
}
