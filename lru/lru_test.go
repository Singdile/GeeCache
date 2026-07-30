package lru_test

import (
	"GeeCache/lru"
	"testing"
)

// todo: 测试几个方法是否有效，回调函数能否正常使用

type String string

func (s String) Len() int {
	return len(s)
}

// TestAddAndGet 测试添加和获取
func TestAddAndGet(t *testing.T) {
	lru := lru.NewCache(int64(128), nil)
	lru.Add("key1", String("1234"))
	if v, ok := lru.Get("key1"); !ok || string(v.(String)) != "1234" {
		t.Fatal("cache hit key1=1234 failed")
	}

	// 尝试Get没有的元素
	if _, ok := lru.Get("key2"); ok {
		t.Fatal("cache Get key2 which not existed,but found.")
	}
}

// TestRemoveOldest 测试删除最近最久未被使用
func TestRemoveOldest(t *testing.T) {
	// 插入准备数据
	lru := lru.NewCache(int64(128), nil)
	lru.Add("key1", String("1234"))
	lru.Add("key2", String("5678"))

	// 断言
	lru.RemoveOldest()
	if lru.Len() != 1 {
		t.Fatal("lru remove failed")
	}

	if _, ok := lru.Get("key1"); ok {
		t.Fatal("lru remove oldest failed")
	}
}

// TestRemoveWhenFull 测试内存满的时候，是否会自动删除最近最久未被使用的元素
func TestRemoveWhenFull(t *testing.T) {
	// 准备数据
	keys := []string{"key1", "key2", "key3"}
	values := []String{String("1234"), String("5678"), String("1253")}

	lru := lru.NewCache(int64(16), nil) //16 bytes
	for i := range len(keys) {
		lru.Add(keys[i], values[i])
	}

	// 断言
	if _, ok := lru.Get("key1"); ok {
		t.Fatal("cache cant remove oldest entry when cache is full")
	}

	if _, ok := lru.Get("key2"); !ok {
		t.Fatal("cache cant remove oldest entry when cache is full")
	}
}

// TestOnEvicted 测试回调函数是否能正常使用
func TestOnEvicted(t *testing.T) {
	// 准备数据
	keys := []string{"key1", "key2", "key3"}
	values := []String{String("1234"), String("5678"), String("1253")}

	deleteKeys := []string{}
	deleteValues := []lru.Value{}

	// 写一个记录删除的key的回调函数
	callback := func(key string, value lru.Value) {
		deleteKeys = append(deleteKeys, key)
		deleteValues = append(deleteValues, value)
	}
	lru := lru.NewCache(int64(16), callback)

	for i := range len(keys) {
		lru.Add(keys[i], values[i])
	}

	t.Log(deleteKeys, deleteValues)
	// 查看写入是否成功
	if len(deleteKeys) <= 0 || len(deleteValues) <= 0 {
		t.Fatal("callback function cant used by lru")
	}
}
