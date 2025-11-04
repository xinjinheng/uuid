package uuid

import (
	"bytes"
	"container/heap"
	"encoding/binary"
	"math/bits"
)

// Compressor UUID压缩器
 type Compressor struct {
	// 哈夫曼树节点
	nodes map[byte]*huffmanNode
	// 编码表
	codeTable map[byte]string
	// 反向编码表
	reverseTable map[string]byte
}

// huffmanNode 哈夫曼树节点
 type huffmanNode struct {
	char  byte
	freq  int
	left  *huffmanNode
	right *huffmanNode
}

// 实现heap.Interface接口
 type huffmanHeap []*huffmanNode

func (h huffmanHeap) Len() int            { return len(h) }
func (h huffmanHeap) Less(i, j int) bool  { return h[i].freq < h[j].freq }
func (h huffmanHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *huffmanHeap) Push(x interface{}) { *h = append(*h, x.(*huffmanNode)) }
func (h *huffmanHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// NewCompressor 创建一个新的UUID压缩器
func NewCompressor() *Compressor {
	return &Compressor{
		nodes:         make(map[byte]*huffmanNode),
		codeTable:     make(map[byte]string),
		reverseTable:  make(map[string]byte),
	}
}

// BuildHuffmanTree 构建哈夫曼树
func (c *Compressor) BuildHuffmanTree(data []byte) {
	// 统计字符频率
	freqMap := make(map[byte]int)
	for _, b := range data {
		freqMap[b]++
	}

	// 创建优先队列
	h := &huffmanHeap{}
	heap.Init(h)
	for char, freq := range freqMap {
		heap.Push(h, &huffmanNode{
			char: char,
			freq: freq,
		})
	}

	// 构建哈夫曼树
	for h.Len() > 1 {
		// 取出两个频率最低的节点
		n1 := heap.Pop(h).(*huffmanNode)
		n2 := heap.Pop(h).(*huffmanNode)
		
		// 创建新节点，频率为两个节点之和
		merged := &huffmanNode{
			freq: n1.freq + n2.freq,
			left: n1,
			right: n2,
		}
		
		heap.Push(h, merged)
	}

	// 根节点
	root := heap.Pop(h).(*huffmanNode)
	
	// 生成编码表
	c.generateCodeTable(root, "")
}

// generateCodeTable 生成哈夫曼编码表
func (c *Compressor) generateCodeTable(node *huffmanNode, code string) {
	if node == nil {
		return
	}
	
	// 叶子节点
	if node.left == nil && node.right == nil {
		c.codeTable[node.char] = code
		c.reverseTable[code] = node.char
		return
	}
	
	// 递归生成左子树和右子树的编码
	c.generateCodeTable(node.left, code+"0")
	c.generateCodeTable(node.right, code+"1")
}

// CompressUUID 压缩单个UUID
func (c *Compressor) CompressUUID(uuid UUID) ([]byte, error) {
	version := uuid.Version()
	var compressed bytes.Buffer
	
	// 写入版本信息
	compressed.WriteByte(byte(version))
	
	switch version {
	case 1, 6:
		// 压缩v1/v6 UUID
		// 提取时间戳
		ts, err := uuid.Time()
		if err != nil {
			return nil, err
		}
		
		// 写入时间戳（10字节）
		timestampBytes := make([]byte, 10)
		binary.BigEndian.PutUint64(timestampBytes[2:], uint64(ts))
		compressed.Write(timestampBytes)
		
		// 提取时钟序列
		clockSeq, err := uuid.ClockSequence()
		if err != nil {
			return nil, err
		}
		
		// 写入时钟序列（2字节）
		clockSeqBytes := make([]byte, 2)
		binary.BigEndian.PutUint16(clockSeqBytes, uint16(clockSeq))
		compressed.Write(clockSeqBytes)
		
		// 提取节点ID
		nodeID, err := uuid.NodeID()
		if err != nil {
			return nil, err
		}
		
		// 写入节点ID（6字节）
		compressed.Write(nodeID)
		
	case 4:
		// 压缩v4 UUID
		// 直接写入UUID字节
		compressed.Write(uuid[:])
		
	case 7:
		// 压缩v7 UUID
		// 提取时间戳（前6字节）
		timestampBytes := uuid[0:6]
		compressed.Write(timestampBytes)
		
		// 提取随机数部分（后10字节）
		randomBytes := uuid[6:16]
		compressed.Write(randomBytes)
		
	default:
		// 不支持的版本，直接返回原始UUID
		compressed.Write(uuid[:])
	}
	
	// 使用哈夫曼编码压缩数据
	return c.compressWithHuffman(compressed.Bytes()), nil
}

// compressWithHuffman 使用哈夫曼编码压缩数据
func (c *Compressor) compressWithHuffman(data []byte) []byte {
	// 如果没有构建哈夫曼树，直接返回原始数据
	if len(c.codeTable) == 0 {
		return data
	}
	
	// 将数据转换为二进制字符串
	var binaryStr string
	for _, b := range data {
		binaryStr += c.codeTable[b]
	}
	
	// 将二进制字符串转换为字节数组
	var compressed []byte
	var currentByte byte
	var bitCount int
	
	for _, bit := range binaryStr {
		currentByte <<= 1
		if bit == '1' {
			currentByte |= 1
		}
		bitCount++
		
		if bitCount == 8 {
			compressed = append(compressed, currentByte)
			currentByte = 0
			bitCount = 0
		}
	}
	
	// 处理剩余的位
	if bitCount > 0 {
		currentByte <<= (8 - bitCount)
		compressed = append(compressed, currentByte)
	}
	
	return compressed
}

// DecompressUUID 解压UUID
func (c *Compressor) DecompressUUID(data []byte) (UUID, error) {
	// 如果使用了哈夫曼编码，先解压
	if len(c.reverseTable) > 0 {
		data = c.decompressWithHuffman(data)
	}
	
	if len(data) < 17 {
		// 无效的压缩数据
		return Nil, ErrInvalidUUIDLength
	}
	
	// 读取版本信息
	version := int(data[0])
	
	var uuid UUID
	
	switch version {
	case 1, 6:
		// 解压v1/v6 UUID
		// 读取时间戳（10字节）
		timestampBytes := data[1:11]
		timestamp := int64(binary.BigEndian.Uint64(timestampBytes[2:]))
		
		// 读取时钟序列（2字节）
		clockSeqBytes := data[11:13]
		clockSeq := int(binary.BigEndian.Uint16(clockSeqBytes))
		
		// 读取节点ID（6字节）
		nodeID := data[13:19]
		
		// 创建UUID
		if version == 1 {
			uuid = NewV1WithTime(NodeID(nodeID), clockSeq, timestamp)
		} else {
			uuid = NewV6WithTime(NodeID(nodeID), clockSeq, timestamp)
		}
		
	case 4:
		// 解压v4 UUID
		copy(uuid[:], data[1:17])
		
	case 7:
		// 解压v7 UUID
		// 读取时间戳（6字节）
		timestampBytes := data[1:7]
		// 读取随机数部分（10字节）
		randomBytes := data[7:17]
		
		// 创建UUID
		copy(uuid[:6], timestampBytes)
		copy(uuid[6:], randomBytes)
		
		// 设置版本和变体
		uuid[6] = (uuid[6] & 0x0f) | 0x70
		uuid[8] = (uuid[8] & 0x3f) | 0x80
		
	default:
		// 不支持的版本，直接返回原始数据
		copy(uuid[:], data[1:17])
	}
	
	return uuid, nil
}

// decompressWithHuffman 使用哈夫曼编码解压数据
func (c *Compressor) decompressWithHuffman(data []byte) []byte {
	// 如果没有反向编码表，直接返回原始数据
	if len(c.reverseTable) == 0 {
		return data
	}
	
	// 将字节数组转换为二进制字符串
	var binaryStr string
	for _, b := range data {
		binaryStr += bits.ReverseBytes8(b) // 注意字节顺序
	}
	
	// 使用反向编码表解压
	var decompressed []byte
	var currentCode string
	
	for _, bit := range binaryStr {
		currentCode += string(bit)
		
		if char, exists := c.reverseTable[currentCode]; exists {
			decompressed = append(decompressed, char)
			currentCode = ""
		}
	}
	
	return decompressed
}

// BatchCompressUUIDs 批量压缩UUID
func (c *Compressor) BatchCompressUUIDs(uuids []UUID) ([]byte, error) {
	// 收集所有UUID的字节数据
	var allData bytes.Buffer
	for _, uuid := range uuids {
		compressed, err := c.CompressUUID(uuid)
		if err != nil {
			return nil, err
		}
		// 写入压缩后的UUID长度和数据
		lengthBytes := make([]byte, 2)
		binary.BigEndian.PutUint16(lengthBytes, uint16(len(compressed)))
		allData.Write(lengthBytes)
		allData.Write(compressed)
	}
	
	return allData.Bytes(), nil
}

// BatchDecompressUUIDs 批量解压UUID
func (c *Compressor) BatchDecompressUUIDs(data []byte) ([]UUID, error) {
	var uuids []UUID
	
	index := 0
	for index < len(data) {
		// 读取压缩后的UUID长度
		if index+2 > len(data) {
			return nil, ErrInvalidUUIDLength
		}
		lengthBytes := data[index : index+2]
		length := int(binary.BigEndian.Uint16(lengthBytes))
		index += 2
		
		// 读取压缩后的UUID数据
		if index+length > len(data) {
			return nil, ErrInvalidUUIDLength
		}
		compressedData := data[index : index+length]
		index += length
		
		// 解压UUID
		uuid, err := c.DecompressUUID(compressedData)
		if err != nil {
			return nil, err
		}
		
		uuids = append(uuids, uuid)
	}
	
	return uuids, nil
}

// CalculateCompressionRatio 计算压缩率
func (c *Compressor) CalculateCompressionRatio(original []byte, compressed []byte) float64 {
	if len(original) == 0 {
		return 0
	}
	return 1.0 - (float64(len(compressed)) / float64(len(original)))
}
