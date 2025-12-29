package mongo

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Link struct {
	ID          bson.ObjectID `bson:"_id"`
	Link        string        `bson:"link"`
	ShortLink   string        `bson:"short_link"`
	SingleUse   bool          `bson:"single_use"`
	ExpiresTime time.Time     `bson:"expires_time"`
	CreatedAt   time.Time     `bson:"created_at"`
}
