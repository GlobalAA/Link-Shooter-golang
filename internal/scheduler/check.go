package scheduler

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func (s *Scheduler) check() {
	now := time.Now()

	filter := bson.M{"expires_time": bson.M{"$lt": now}}

	links, err := s.mongo.GetAllByWhere(context.Background(), s.collection, &filter)

	if err != nil {
		log.Fatal(err)
	}

	for _, link := range links {
		if err = s.mongo.Delete(context.Background(), s.collection, &link.ShortLink); err != nil {
			log.Println(err.Error())
			continue
		}
		log.Printf("deleted %s", link.ShortLink)
	}
}
