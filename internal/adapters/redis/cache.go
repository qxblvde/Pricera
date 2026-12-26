package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/qxblvde/Pricera/internal/domain"
	goredis "github.com/redis/go-redis/v9"
)

type Cache struct{ client *goredis.Client }

func New(url string) *Cache {
	options, err := goredis.ParseURL(url)
	if err != nil {
		options = &goredis.Options{Addr: "localhost:6379"}
	}
	options.MaxRetries = -1
	options.DialTimeout = 150 * time.Millisecond
	options.ReadTimeout = 200 * time.Millisecond
	options.WriteTimeout = 200 * time.Millisecond
	return &Cache{client: goredis.NewClient(options)}
}

func (c *Cache) Get(ctx context.Context, key string) (*domain.Product, error) {
	value, err := c.client.Get(ctx, "product-price:"+key).Bytes()
	if err != nil {
		return nil, err
	}
	var product domain.Product
	err = json.Unmarshal(value, &product)
	return &product, err
}

func (c *Cache) Set(ctx context.Context, key string, product domain.Product) error {
	value, err := json.Marshal(product)
	if err != nil {
		return err
	}
	// A delayed cache fill must not overwrite a newer committed revision.
	return c.client.Eval(ctx, `
 local old=redis.call('GET',KEYS[1])
 if not old or (cjson.decode(old).Revision or 0)<=tonumber(ARGV[1]) then
   redis.call('SET',KEYS[1],ARGV[2],'EX',30)
 end
 return 1`, []string{"product-price:" + key}, product.Revision, value).Err()
}
