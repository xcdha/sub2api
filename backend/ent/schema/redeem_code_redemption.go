package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RedeemCodeRedemption stores an immutable snapshot for each redeem operation.
type RedeemCodeRedemption struct {
	ent.Schema
}

func (RedeemCodeRedemption) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "redeem_code_redemptions"}}
}

func (RedeemCodeRedemption) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("redeem_code_id"),
		field.String("code").MaxLen(32).Default(""),
		field.String("notes").SchemaType(map[string]string{dialect.Postgres: "text"}).Default(""),
		field.Time("code_created_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("expires_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.String("group_name").MaxLen(255).Default(""),
		field.Int64("user_id").Optional().Nillable(),
		field.String("user_email").MaxLen(255).Default(""),
		field.Time("redeemed_at").Default(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("released_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.String("type").MaxLen(20),
		field.Float("value").SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Int64("group_id").Optional().Nillable(),
		field.Int("validity_days").Default(0),
		field.String("source").MaxLen(40).Default("redeem"),
	}
}

func (RedeemCodeRedemption) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("redeem_code_redemptions").Field("user_id").Unique().Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (RedeemCodeRedemption) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("redeem_code_id", "user_id").Unique().Annotations(entsql.IndexWhere("released_at IS NULL AND user_id IS NOT NULL")),
		index.Fields("code", "redeemed_at", "id"),
		index.Fields("user_id", "redeemed_at", "id"),
		index.Fields("redeem_code_id", "redeemed_at", "id"),
	}
}
