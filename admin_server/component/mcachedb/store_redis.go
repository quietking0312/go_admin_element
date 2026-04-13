package mcachedb

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore Redis存储实现（作为二级缓存）
type RedisStore struct {
	client     *redis.Client
	keyPrefix  string
	defaultTTL time.Duration
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr         string
	Password     string
	DB           int
	KeyPrefix    string
	DefaultTTL   time.Duration
	PoolSize     int
	MinIdleConns int
}

// DefaultRedisConfig 默认Redis配置
func DefaultRedisConfig() *RedisConfig {
	return &RedisConfig{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		KeyPrefix:    "mcachedb:",
		DefaultTTL:   5 * time.Minute, // Redis默认过期时间
		PoolSize:     10,
		MinIdleConns: 2,
	}
}

// NewRedisStore 创建Redis存储
func NewRedisStore(config *RedisConfig) (*RedisStore, error) {
	if config == nil {
		config = DefaultRedisConfig()
	}

	client := redis.NewClient(&redis.Options{
		Addr:         config.Addr,
		Password:     config.Password,
		DB:           config.DB,
		PoolSize:     config.PoolSize,
		MinIdleConns: config.MinIdleConns,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connect failed: %w", err)
	}

	return &RedisStore{
		client:     client,
		keyPrefix:  config.KeyPrefix,
		defaultTTL: config.DefaultTTL,
	}, nil
}

// makeKey 生成带前缀的key
func (s *RedisStore) makeKey(key string) string {
	return s.keyPrefix + key
}

// Get 从Redis获取
func (s *RedisStore) Get(ctx context.Context, key string) (Entity, error) {
	data, err := s.client.Get(ctx, s.makeKey(key)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 解析为通用实体包装器
	var wrapper EntityWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	return &wrapper, nil
}

// MGet 批量获取
func (s *RedisStore) MGet(ctx context.Context, keys []string) (map[string]Entity, error) {
	if len(keys) == 0 {
		return make(map[string]Entity), nil
	}

	// 添加前缀
	prefixedKeys := make([]string, len(keys))
	for i, key := range keys {
		prefixedKeys[i] = s.makeKey(key)
	}

	results, err := s.client.MGet(ctx, prefixedKeys...).Result()
	if err != nil {
		return nil, err
	}

	entities := make(map[string]Entity)
	for i, result := range results {
		if result == nil {
			continue
		}

		data, ok := result.(string)
		if !ok {
			continue
		}

		var wrapper EntityWrapper
		if err := json.Unmarshal([]byte(data), &wrapper); err != nil {
			continue
		}

		entities[keys[i]] = &wrapper
	}

	return entities, nil
}

// Set 设置到Redis
func (s *RedisStore) Set(ctx context.Context, entity Entity) error {
	// 包装实体
	wrapper := &EntityWrapper{
		BaseEntity: *NewBaseEntity(entity.CacheKey()),
		Data:       entity,
	}
	wrapper.Ver = entity.Version()
	wrapper.DelFlag = entity.IsDeleted()

	data, err := json.Marshal(wrapper)
	if err != nil {
		return err
	}

	key := s.makeKey(entity.CacheKey())

	// 计算TTL
	ttl := s.defaultTTL
	if ttl > 0 {
		return s.client.Set(ctx, key, data, ttl).Err()
	}
	return s.client.Set(ctx, key, data, 0).Err()
}

// MSet 批量设置
func (s *RedisStore) MSet(ctx context.Context, entities []Entity) error {
	if len(entities) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()

	for _, entity := range entities {
		wrapper := &EntityWrapper{
			BaseEntity: *NewBaseEntity(entity.CacheKey()),
			Data:       entity,
		}
		wrapper.Ver = entity.Version()
		wrapper.DelFlag = entity.IsDeleted()

		data, err := json.Marshal(wrapper)
		if err != nil {
			return err
		}

		key := s.makeKey(entity.CacheKey())
		pipe.Set(ctx, key, data, s.defaultTTL)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// Delete 从Redis删除
func (s *RedisStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, s.makeKey(key)).Err()
}

// MDelete 批量删除
func (s *RedisStore) MDelete(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	prefixedKeys := make([]string, len(keys))
	for i, key := range keys {
		prefixedKeys[i] = s.makeKey(key)
	}

	return s.client.Del(ctx, prefixedKeys...).Err()
}

// Close 关闭连接
func (s *RedisStore) Close() error {
	return s.client.Close()
}

// Publish 发布消息（用于缓存同步）
func (s *RedisStore) Publish(ctx context.Context, channel string, message string) error {
	return s.client.Publish(ctx, channel, message).Err()
}

// Subscribe 订阅消息
func (s *RedisStore) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return s.client.Subscribe(ctx, channels...)
}
