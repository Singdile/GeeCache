package geecache

import (
	"fmt"
	"log"
	"reflect"
	"testing"
)

func TestGetter(t *testing.T) {
	var f Getter = GetterFunc(func(key string) ([]byte, error) { return []byte(key), nil })

	expect := []byte("key")

	if v, _ := f.Get("key"); !reflect.DeepEqual(v, expect) {
		t.Errorf("callback failed")
	}
}

// 模拟数据库
var db = map[string]string{
	"TOM":  "630",
	"JACK": "580",
	"SAM":  "560",
}

// TestGet 测试Group的Get方法
func TestGet(t *testing.T) {
	loadCounts := make(map[string]int, len(db)) //统计某一个key,调用回调函数的次数
	// 创建score Group
	gee := NewGroup("score", 2<<10, GetterFunc(
		func(key string) ([]byte, error) {
			log.Println("[slowDB] search key", key)
			if v, ok := db[key]; ok {
				if _, ok := loadCounts[key]; !ok {
					loadCounts[key] = 0
				}
				loadCounts[key] += 1
				return []byte(v), nil
			}
			return nil, fmt.Errorf("%s not exists", key)
		}))

	for k, v := range db {
		if view, err := gee.Get(k); err != nil || view.String() != v {
			t.Fatalf("failed to get value of %s", k)
		} //load from callback functin

		if _, err := gee.Get(k); err != nil || loadCounts[k] > 1 {
			t.Fatalf("cache %s miss", k)
		} // cache hit
	}

	// 查询不存在的数据的时候，应该返回 空数据和error
	if view, err := gee.Get("unknown"); err == nil {
		t.Fatalf("the value of unknown should be empty,but %s got", view)
	}
}
