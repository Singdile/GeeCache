// Package consistent 实现一致性哈希算法，用于节点在本地没有缓存的时候找到合适的远端节点请求数据
//
// 举例: 有10个分布式缓存节点，当我们在某一个缓存节点请求 TOM 的信息的时候没有，这个时候该节点发送请求到另一个外部节点。
// 下一次，又有一个节点请求 TOM 的信息。这个时候，有随机的从剩下9台中选择一台发起请求。这会导致，多个节点存储相同的数据。
// 所以我们可以设计一个方法，使得同样的一个key TOM,每次都请求到节点2上面去。
// 这里有一个问题，就是当节点2宕机之后，我们也就访问不到TOM了。所以我们应该在节点2附近的节点冗余保存TOM的信息。当节点2下线之后，
// 对于请求 TOM 的信息，应该由之前的节点2的下一个节点来处理
package consistent

import (
	"hash/crc32"
	"slices"
	"sort"
	"strconv"
)

// Hash maps data to uin32, 将 key 映射到uint32空间
type Hash func(data []byte) uint32

// Map 包含所有 key 的映射关系
type Map struct {
	hash       Hash              //hash函数
	replicates int               //将一个实际节点虚拟化为几个虚拟节点
	keys       []uint32          //哈希环,虚拟节点的哈希值,sorted
	hashMap    map[uint32]string //虚拟节点和实际节点的映射表,键是虚拟节点的哈希值，值是实际节点的名称
}

func NewMap(replicates int, fn Hash) *Map {
	m := &Map{
		hash:       fn,
		replicates: replicates,
		hashMap:    make(map[uint32]string),
	}

	if m.hash == nil {
		m.hash = crc32.ChecksumIEEE //默认的hash，将任意输入转换为一个32位无符号整数;相同输入相同输出;输出值相对均匀
	}

	return m
}

// Add 添加真实节点名称，允许同时传入多个真实节点
func (m *Map) Add(keys ...string) {
	for _, key := range keys {
		for i := 0; i < m.replicates; i++ { //每一个真实的key,虚拟化出 replicates 个虚拟的节点
			hash := m.hash([]byte(strconv.Itoa(i) + key))
			m.keys = append(m.keys, hash) //登记虚拟节点的哈希值
			m.hashMap[hash] = key
		}
	}
	slices.Sort(m.keys)

}

// Get 实现查找 key 对应的节点
func (m *Map) Get(key string) string {
	if len(m.keys) == 0 {
		return ""
	}

	hash := m.hash([]byte(key))
	idx := sort.Search(len(m.keys), func(i int) bool { //二分查找到第一个比 hash 大的值作为选择的虚拟节点的索引
		return m.keys[uint32(i)] >= hash
	})

	return m.hashMap[m.keys[idx%len(m.keys)]] //找到虚拟节点对应的实际节点, 由于idx有可能刚好等于len(m.keys)所以需要取模操作
}
