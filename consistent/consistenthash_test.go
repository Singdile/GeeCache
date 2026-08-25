package consistent

import (
	"strconv"
	"testing"
)

// TestHashing 测试一致性哈希算法能不能正确将key映射到对应的节点
func TestHashing(t *testing.T) {
	// 自定义测试的hash函数
	hash := func(data []byte) uint32 {
		i, _ := strconv.Atoi(string(data))
		return uint32(i)
	}

	// 初始化映射节点关系
	hashMap := NewMap(3, hash)

	// 加入实际节点
	// 实际上会创建虚拟节点:
	// 06 16 26 => 对应实际节点 "6"
	// 04 14 24 => 对应实际节点 "4"
	// 02 12 22 => 对应实际节点 "2"
	// 排序之后，hashMap.keys == [2,4,6,12,14,16,22,24,26]
	hashMap.Add("6", "4", "2")

	// 测试例子
	testcases := map[string]string{
		"2":  "2",
		"13": "4",
		"23": "4",
		"28": "2",
	}

	for key, v := range testcases {
		if hashMap.Get(key) != v {
			t.Errorf("asking for %s,should got node %s,but got node %s", key, v, hashMap.Get(key))
		}
	}

	hashMap.Add("8")
	// 排序之后，hashMap.keys == [2,4,6,8,12,14,16,18,22,24,26,28]
	testcases["28"] = "8"
	for key, v := range testcases {
		if hashMap.Get(key) != v {
			t.Errorf("asking for %s,should got node %s,but got node %s", key, v, hashMap.Get(key))
		}
	}
}
