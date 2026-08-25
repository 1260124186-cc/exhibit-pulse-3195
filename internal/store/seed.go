package store

import (
	"example.com/exhibit-pulse/internal/domain"
	"time"
)

func LoadDemo(repository Repository, now time.Time) error {
	gallery, err := domain.NewGallery("gallery-north", "北翼光影厅", "north", 4, domain.ClimateControlled, now)
	if err != nil {
		return err
	}
	if err = repository.CreateGallery(gallery); err != nil {
		return err
	}
	open, err := domain.NewGallery("gallery-courtyard", "庭院展厅", "courtyard", 6, domain.ClimateOpen, now)
	if err != nil {
		return err
	}
	if err = repository.CreateGallery(open); err != nil {
		return err
	}
	for _, item := range []struct {
		id, title, collection string
		care                  domain.CareLevel
		tags                  []string
	}{{"exhibit-demo-001", "星图修复稿", "天文器物", domain.CareControlled, []string{"纸本", "演示"}}, {"exhibit-demo-002", "海港手稿", "地方档案", domain.CareSensitive, []string{"手稿", "演示"}}, {"exhibit-demo-003", "陶片组合", "考古陈列", domain.CareStandard, []string{"陶器", "演示"}}} {
		exhibit, createErr := domain.NewExhibit(item.id, item.title, item.collection, item.care, item.tags, now)
		if createErr != nil {
			return createErr
		}
		if createErr = exhibit.MarkReady(now); createErr != nil {
			return createErr
		}
		if createErr = repository.CreateExhibit(exhibit); createErr != nil {
			return createErr
		}
	}
	rotation, err := domain.NewRotation("rotation-demo-001", "秋季光影选展", "gallery-north", "林策展", now.Add(24*time.Hour), now.Add(30*24*time.Hour), now)
	if err != nil {
		return err
	}
	if err = rotation.AddExhibit("exhibit-demo-001", gallery.Capacity, now); err != nil {
		return err
	}
	if err = rotation.AddExhibit("exhibit-demo-002", gallery.Capacity, now); err != nil {
		return err
	}
	if err = repository.CreateRotation(rotation); err != nil {
		return err
	}
	return repository.AppendEvent(domain.NewEvent("event-demo-001", rotation.ID, domain.EventRotationCreated, "已创建演示轮换计划", now))
}
