package scheduler

import (
	"GlobalAA/test/internal/mongo"
	"log"
	"time"

	"github.com/go-co-op/gocron/v2"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
)

type Scheduler struct {
	scheduler  gocron.Scheduler
	mongo      *mongo.DB
	collection *driver.Collection
}

func New(db *mongo.DB) Scheduler {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		log.Fatal(err)
	}
	collection := db.GetCollection("links")

	return Scheduler{
		scheduler:  scheduler,
		mongo:      db,
		collection: collection,
	}
}

func (s *Scheduler) InitJobs() error {
	_, err := s.scheduler.NewJob(
		gocron.DurationJob(
			10*time.Minute,
		),
		gocron.NewTask(
			func() {
				s.check()
			},
		),
	)
	return err
}

func (s *Scheduler) Run() {
	s.scheduler.Start()
}
