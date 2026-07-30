package lru

import (
	"container/list"
)

// Cache 是 LRU 算法对对应的缓存。目前还是并发不安全的
type Cache struct {
	maxBytes  int64                         //允许的最大占用内存
	curBytes  int64                         //当前已经使用的内存大小
	ll        *list.List                    //保存数据的双向链表,front是最新的元素，back是最老的元素
	cache     map[string]*list.Element      // key-value, value 是指向存储数据的节点的指针
	OnEvicted func(key string, value Value) //保留的回调函数，用于删除元素的时候触发调用
}

// entry 表示双向链表节点的数据nn类型。存储了键值对
type entry struct {
	key   string
	value Value
}

// Value 接口，能够调用 Len() 返回占用的字节大小
type Value interface {
	Len() int
}

// NewCache 是 Cache的构造器
func NewCache(maxBytes int64, onEvicted func(key string, value Value)) *Cache {
	return &Cache{
		maxBytes:  maxBytes,
		curBytes:  0,
		ll:        list.New(),
		cache:     make(map[string]*list.Element),
		OnEvicted: onEvicted,
	}
}

// LRU 查找功能
func (c *Cache) Get(key string) (value Value, ok bool) {
	// 1. 从字典map中查找到双向链表的节点
	element, ok := c.cache[key]

	if ok {
		kv := element.Value.(entry)
		value = kv.value
		// 2. 将该节点移动到front
		c.ll.MoveToFront(element)
	}

	return value, ok
}

// RemoveOldest LRU删除最近最少被使用的元素
func (c *Cache) RemoveOldest() {
	element := c.ll.Back() //取出最老的元素，准备删除

	if element != nil {
		c.ll.Remove(element)                                     //节点断开链接，但是还没有释放空间
		kv, _ := element.Value.(entry)                           //取出数据节点数据kv
		delete(c.cache, kv.key)                                  //从缓存map中实际删除该数据
		c.curBytes -= int64(kv.value.Len()) + int64(len(kv.key)) //缓存数据占用的空间 key + value
		if c.OnEvicted != nil {
			c.OnEvicted(kv.key, kv.value)
		}
	}
	return
}

// Add 增添缓存元素
func (c *Cache) Add(key string, value Value) {
	// 首先判断key是否存在
	if element, ok := c.cache[key]; ok {
		//存在覆盖原本的值
		c.ll.MoveToFront(element) //移动到front
		kv := element.Value.(entry)
		c.curBytes += int64(value.Len()) - int64(kv.value.Len()) //更新内存占用
		kv.value = value
		element.Value = kv //覆盖
	} else {
		// 2. 不存在，增添key-value
		inserEntry := entry{
			key:   key,
			value: value,
		}
		ele := c.ll.PushFront(inserEntry)                  //增添数据节点
		c.cache[key] = ele                                 //增添到cache map
		c.curBytes += int64(len(key)) + int64(value.Len()) //更新内存占用
	}

	for c.maxBytes > 0 && c.maxBytes < c.curBytes {
		c.RemoveOldest() //淘汰
	}
}

// Len() 返回缓存记录的entry数目
func (c *Cache) Len() int {
	return c.ll.Len()
}
