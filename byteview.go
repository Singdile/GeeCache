package geecache

// ByteView 保存不可变的数据视角
type ByteView struct {
	b []byte //真实的缓存值
}

// Len returns the view's length; 缓存对象必须实现 Value 接口，返回其占内存的大小
func (v ByteView) Len() int {
	return len(v.b)
}

// ByteSlice 返回data的slice 形式的copy值
func (v ByteView) ByteSlice() []byte {
	return CloneBytes(v.b)
}

// String 返回string形式的data数据
func (v ByteView) String() string {
	return string(v.b)
}

func CloneBytes(b []byte) []byte {
	c := make([]byte, len(b))
	copy(c, b)
	return c
}
