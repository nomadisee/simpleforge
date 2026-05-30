package cache

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	attributeGroupCacheKey = "attribute_group"
)

type attributeGroupRecord struct {
	attributeGroupId string `db:"attribute_group_id"`
	attributeId      string `db:"attribute_id"`
	name             string `db:"name"`
}

type AttributeGroupCache struct {
	Redis[attributeGroupRecord]
}

func NewAttributeGroupCache(client *redis.Client) *AttributeGroupCache {
	return &AttributeGroupCache{
		Redis: NewRedis[attributeGroupRecord](client, attributeGroupCacheKey),
	}
}

func (c AttributeGroupCache) UpsertGroups(ctx context.Context, attributeGroups map[metric.AttributeId]metric.Attribute) error {
	var attributes []redis.Z
	for _, attributeGroup := range attributeGroups {
		score := 0.0
		attributes = append(attributes, localslice.Map(attributeGroup.Options(), func(a metric.AttributeOption) redis.Z {
			score++
			return redis.Z{
				Score:  score,
				Member: c.attributeGroupRecord(attributeGroup, a),
			}
		})...)
	}

	c.ZAdd(ctx, attributes...)
	return nil
}

func (c AttributeGroupCache) UpsertGroup(ctx context.Context, attributeGroup metric.Attribute) error {
	score := 0.0
	attributes := localslice.Map(attributeGroup.Options(), func(a metric.AttributeOption) redis.Z {
		score++
		return redis.Z{
			Score:  score,
			Member: c.attributeGroupRecord(attributeGroup, a),
		}
	})

	c.cache.ZAdd(ctx, attributeGroupCacheKey, attributes...)
	return nil
}

func (c AttributeGroupCache) GetGroups(ctx context.Context) (map[metric.AttributeId]metric.Attribute, bool, error) {
	records, err := c.GetAllOrdered(ctx)
	if err != nil {
		if err == redis.Nil {
			return nil, false, nil
		}
		return nil, false, err
	}

	attributeGroups := make(map[metric.AttributeId]metric.Attribute)
	for _, record := range records {
		attributeGroupUuid, err := uuid.Parse(record.attributeGroupId)
		if err != nil {
			return nil, false, err
		}
		attributeGroupId := metric.AttributeId(attributeGroupUuid)

		var attributeGroup metric.Attribute
		if existing, ok := attributeGroups[attributeGroupId]; ok {
			attributeGroup = existing
		}

		attributeUuid, err := uuid.Parse(record.attributeId)
		if err != nil {
			return nil, false, err
		}

		attribute := metric.ReconstituteAttributeOption(
			metric.AttributeOptionDto{
				Id:   attributeUuid,
				Name: record.name,
			},
		)

		attributeGroup.AddAttribute(attribute)
		attributeGroups[attributeGroupId] = attributeGroup
	}

	return attributeGroups, true, nil
}

func (c AttributeGroupCache) attributeGroupRecord(attributeGroup metric.Attribute, attribute metric.AttributeOption) attributeGroupRecord {
	return attributeGroupRecord{
		attributeGroupId: attributeGroup.Id().String(),
		attributeId:      attribute.Id().String(),
		name:             attribute.Name().String(),
	}
}
