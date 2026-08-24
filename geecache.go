// Package geecache 负责与外部交互，控制缓存存储和获取的主流程
package geecache

import (
	"fmt"
	"log"
	"sync"
)

// 当缓存不存在的时候，应该从数据源获取数据并添加到缓存中。但是我们不应该自己实现各种各样的数据源配置。所以设计一个回调函数，让用户自己实现调用该函数，获取源数据的操作。

// Getter 定义接口
type Getter interface {
	Get(key string) ([]byte, error) //回调函数,获取二进制的源数据
}

// GetterFunc 函数类型
type GetterFunc func(key string) ([]byte, error)

// Get 为GetterFunc函数类型实现Getter接口
func (f GetterFunc) Get(key string) ([]byte, error) {
	return f(key)
}

// Group 是 一个 cache 的命名空间
// 比如缓存学生的信息的命名可以为 info
type Group struct {
	name      string //缓存命名空间
	getter    Getter //未命中时获取源数据的回调函数
	mainCache cache  //并发缓存
}

var (
	mu     sync.RWMutex              //读写互斥锁; 读读不互斥;读写互斥;写写互斥
	groups = make(map[string]*Group) //全局变量，保存所有的group
)

// NewGroup 实例化一个Group
func NewGroup(name string, cacheBytes int64, getter Getter) *Group {
	if getter == nil {
		panic("nil Getter")
	}

	mu.Lock()
	defer mu.Unlock()

	g := &Group{
		name:      name,
		getter:    getter,
		mainCache: cache{cacheBytes: cacheBytes},
	}

	groups[name] = g

	return g
}

// GetGroup 返回对应命名空间的Group
func GetGroup(name string) *Group {
	mu.RLock()
	g := groups[name]
	mu.RUnlock()
	return g
}

// Get 根据 key 从缓存中获取数据
func (g *Group) Get(key string) (ByteView, error) {
	if key == "" {
		return ByteView{}, fmt.Errorf("key is required")
	}

	// 命中
	if v, ok := g.mainCache.get(key); ok {
		log.Println("[cache hit]")
		return v, nil
	}

	// 未命中，获取数据
	return g.load(key)
}

func (g *Group) load(key string) (ByteView, error) {
	return g.getLocally(key)
}

func (g *Group) getLocally(key string) (ByteView, error) {
	bytes, err := g.getter.Get(key) //获取源数据
	if err != nil {
		return ByteView{}, err
	}

	value := ByteView{b: CloneBytes(bytes)}
	g.populateCache(key, value)
	return value, nil
}

func (g *Group) populateCache(key string, value ByteView) {
	g.mainCache.add(key, value)
}
