package cache

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	groupCacheKey = "group"
)

type groupRecord struct {
	groupId     string `db:"group_id"`
	attributeId string `db:"attribute_id"`
	name        string `db:"name"`
}

type GroupCache struct {
	Redis[groupRecord]
}

func NewGroupCache(client *redis.Client) *GroupCache {
	return &GroupCache{
		Redis: NewRedis[groupRecord](client, groupCacheKey),
	}
}

func (c GroupCache) UpsertGroups(ctx context.Context, groups map[metric.GroupId]metric.AttributeGroup) error {
	var attributes []redis.Z
	for _, group := range groups {
		score := 0.0
		attributes = append(attributes, localslice.Map(group.Attributes(), func(a metric.Attribute) redis.Z {
			score++
			return redis.Z{
				Score:  score,
				Member: c.groupRecord(group, a),
			}
		})...)
	}

	c.ZAdd(ctx, attributes...)
	return nil
}

func (c GroupCache) UpsertGroup(ctx context.Context, group metric.AttributeGroup) error {
	score := 0.0
	attributes := localslice.Map(group.Attributes(), func(a metric.Attribute) redis.Z {
		score++
		return redis.Z{
			Score:  score,
			Member: c.groupRecord(group, a),
		}
	})

	c.cache.ZAdd(ctx, groupCacheKey, attributes...)
	return nil
}

func (c GroupCache) GetGroups(ctx context.Context) (map[metric.GroupId]metric.AttributeGroup, bool, error) {
	records, err := c.GetAllOrdered(ctx)
	if err != nil {
		if err == redis.Nil {
			return nil, false, nil
		}
		return nil, false, err
	}

	groups := make(map[metric.GroupId]metric.AttributeGroup)
	for _, record := range records {
		groupUuid, err := uuid.Parse(record.groupId)
		if err != nil {
			return nil, false, err
		}
		groupId := metric.GroupId(groupUuid)

		var group metric.AttributeGroup
		if existing, ok := groups[groupId]; ok {
			group = existing
		}

		attributeUuid, err := uuid.Parse(record.attributeId)
		if err != nil {
			return nil, false, err
		}

		attribute := metric.ReconstituteAttribute(
			metric.AttributeDto{
				Id:   attributeUuid,
				Name: record.name,
			},
			&group,
		)

		group.AddAttribute(attribute)
		groups[groupId] = group
	}

	return groups, true, nil
}

func (c GroupCache) groupRecord(group metric.AttributeGroup, attribute metric.Attribute) groupRecord {
	return groupRecord{
		groupId:     group.Id().String(),
		attributeId: attribute.Id().String(),
		name:        attribute.Name().String(),
	}
}
