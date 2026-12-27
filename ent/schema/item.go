package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Item is a placeholder. Replace it with your own models.
type Item struct{ ent.Schema }

func (Item) Fields() []ent.Field {
	return []ent.Field{field.String("name").NotEmpty()}
}
