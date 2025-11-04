package uuid

import (
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"
)

// LockConflictDetector 是基于UUID的分布式锁冲突检测系统
type LockConflictDetector struct {
	// 时空指纹库，存储每个节点的UUID生成模式
	fingerprintDB map[string]*NodeFingerprint
	// 用于保护fingerprintDB的互斥锁
	mutex sync.RWMutex
	// 冲突预警阈值
	conflictThreshold float64
	// 动态窗口大小
	windowSize int
}

// NodeFingerprint 表示一个节点的UUID生成指纹
type NodeFingerprint struct {
	NodeID string // 节点ID
	// 时间戳跳变幅度统计
	timestampJumps []float64
	// 随机数序列
	randomSequences [][]byte
	// 最后一次UUID生成时间
	lastTimestamp int64
	// 生成的UUID总数
	count int
}

// NewLockConflictDetector 创建一个新的锁冲突检测器
func NewLockConflictDetector() *LockConflictDetector {
	return &LockConflictDetector{
		fingerprintDB:     make(map[string]*NodeFingerprint),
		conflictThreshold: 0.8, // 默认阈值
		windowSize:        100, // 默认窗口大小
	}
}

// SetConflictThreshold 设置冲突预警阈值
func (detector *LockConflictDetector) SetConflictThreshold(threshold float64) {
	detector.mutex.Lock()
	defer detector.mutex.Unlock()
	if threshold > 0 && threshold < 1 {
		detector.conflictThreshold = threshold
	}
}

// SetWindowSize 设置动态窗口大小
func (detector *LockConflictDetector) SetWindowSize(size int) {
	detector.mutex.Lock()
	defer detector.mutex.Unlock()
	if size > 0 {
		detector.windowSize = size
	}
}

// AnalyzeUUID 分析一个UUID并更新指纹库
func (detector *LockConflictDetector) AnalyzeUUID(uuid UUID) {
	version := uuid.Version()
	if version != 1 && version != 6 && version != 7 {
		// 只分析支持时间戳的UUID版本
		return
	}

	// 提取节点ID和时间戳
	var nodeID string
	var timestamp int64

	if version == 1 || version == 6 {
		node, err := uuid.NodeID()
		if err != nil {
			return
		}
		nodeID = string(node)
		ts, err := uuid.Time()
		if err != nil {
			return
		}
		timestamp = int64(ts)
	} else if version == 7 {
		// 对于v7，使用前48位作为时间戳（毫秒精度）
		timestamp = int64(uuid[0])<<40 | int64(uuid[1])<<32 | int64(uuid[2])<<24 | int64(uuid[3])<<16 | int64(uuid[4])<<8 | int64(uuid[5])
		// 使用后112位作为随机数序列
		random := make([]byte, 14)
		copy(random, uuid[6:20])
		nodeID = string(random) // 对于v7，使用随机部分作为节点ID的替代
	}

	// 更新指纹库
	detector.mutex.Lock()
	defer detector.mutex.Unlock()

	fingerprint, exists := detector.fingerprintDB[nodeID]
	if !exists {
		fingerprint = &NodeFingerprint{
			NodeID:           nodeID,
			timestampJumps:   make([]float64, 0, detector.windowSize),
			randomSequences:  make([][]byte, 0, detector.windowSize),
			lastTimestamp:    timestamp,
			count:            1,
		}
		detector.fingerprintDB[nodeID] = fingerprint
		return
	}

	// 计算时间戳跳变幅度
	if fingerprint.lastTimestamp > 0 {
		jump := math.Abs(float64(timestamp - fingerprint.lastTimestamp))
		fingerprint.timestampJumps = append(fingerprint.timestampJumps, jump)
		// 保持窗口大小
		if len(fingerprint.timestampJumps) > detector.windowSize {
			fingerprint.timestampJumps = fingerprint.timestampJumps[len(fingerprint.timestampJumps)-detector.windowSize:]
		}
	}

	// 保存随机数序列
	if version == 1 || version == 6 {
		// 对于v1和v6，随机部分是时钟序列（14位）
		clockSeq, err := uuid.ClockSequence()
		if err != nil {
			return
		}
		random := make([]byte, 2)
		random[0] = byte(clockSeq >> 8)
		random[1] = byte(clockSeq & 0xff)
		fingerprint.randomSequences = append(fingerprint.randomSequences, random)
	} else if version == 7 {
		// 对于v7，随机部分是后112位
		random := make([]byte, 14)
		copy(random, uuid[6:20])
		fingerprint.randomSequences = append(fingerprint.randomSequences, random)
	}

	// 保持窗口大小
	if len(fingerprint.randomSequences) > detector.windowSize {
		fingerprint.randomSequences = fingerprint.randomSequences[len(fingerprint.randomSequences)-detector.windowSize:]
	}

	fingerprint.lastTimestamp = timestamp
	fingerprint.count++
}

// CalculateEntropy 计算节点ID分布的熵值
func (detector *LockConflictDetector) CalculateEntropy() float64 {
	detector.mutex.RLock()
	defer detector.mutex.RUnlock()

	if len(detector.fingerprintDB) == 0 {
		return 0
	}

	// 计算概率分布
	var total int
	probabilities := make(map[string]float64)
	for _, fingerprint := range detector.fingerprintDB {
		total += fingerprint.count
	}
	for nodeID, fingerprint := range detector.fingerprintDB {
		probabilities[nodeID] = float64(fingerprint.count) / float64(total)
	}

	// 计算熵
	var entropy float64
	for _, prob := range probabilities {
		if prob > 0 {
			entropy -= prob * math.Log2(prob)
		}
	}

	return entropy
}

// CalculateRandomCorrelation 计算随机数序列的相关性
func (detector *LockConflictDetector) CalculateRandomCorrelation(nodeID string) float64 {
	detector.mutex.RLock()
	defer detector.mutex.RUnlock()

	fingerprint, exists := detector.fingerprintDB[nodeID]
	if !exists || len(fingerprint.randomSequences) < 2 {
		return 0
	}

	// 计算自相关系数
	var correlation float64
	var sumXY float64
	var sumX float64
	var sumY float64
	var sumX2 float64
	var sumY2 float64

	sequences := fingerprint.randomSequences
	for i := 0; i < len(sequences)-1; i++ {
		// 将字节序列转换为数值
		var x, y float64
		for j := 0; j < len(sequences[i]); j++ {
			x = x*256 + float64(sequences[i][j])
			y = y*256 + float64(sequences[i+1][j])
		}

		sumXY += x * y
		sumX += x
		sumY += y
		sumX2 += x * x
		sumY2 += y * y
	}

	n := float64(len(sequences) - 1)
	numerator := n*sumXY - sumX*sumY
	denominator := math.Sqrt((n*sumX2 - sumX*sumX) * (n*sumY2 - sumY*sumY))

	if denominator != 0 {
		correlation = numerator / denominator
	}

	return math.Abs(correlation)
}

// PredictConflictRisk 预测分布式锁冲突风险
func (detector *LockConflictDetector) PredictConflictRisk() (float64, bool) {
	detector.mutex.RLock()
	defer detector.mutex.RUnlock()

	if len(detector.fingerprintDB) == 0 {
		return 0, false
	}

	// 计算平均时间戳跳变幅度
	var totalJump float64
	var nodeCount int
	for _, fingerprint := range detector.fingerprintDB {
		if len(fingerprint.timestampJumps) > 0 {
			var sumJump float64
			for _, jump := range fingerprint.timestampJumps {
				sumJump += jump
			}
			totalJump += sumJump / float64(len(fingerprint.timestampJumps))
			nodeCount++
		}
	}

	if nodeCount == 0 {
		return 0, false
	}

	averageJump := totalJump / float64(nodeCount)

	// 计算节点ID分布熵
	entropy := detector.CalculateEntropy()

	// 计算平均随机数序列相关性
	var totalCorrelation float64
	for nodeID := range detector.fingerprintDB {
		correlation := detector.CalculateRandomCorrelation(nodeID)
		totalCorrelation += correlation
	}
	averageCorrelation := totalCorrelation / float64(len(detector.fingerprintDB))

	// 综合计算冲突风险
	// 时间戳跳变越小，冲突风险越高
	jumpRisk := 1 - math.Tanh(averageJump/1000) // 假设时间戳单位是纳秒
	// 熵值越小，冲突风险越高
	entropyRisk := 1 - entropy/math.Log2(float64(len(detector.fingerprintDB)))
	// 随机数相关性越高，冲突风险越高
	correlationRisk := averageCorrelation

	// 加权平均
	conflictRisk := (jumpRisk*0.5 + entropyRisk*0.3 + correlationRisk*0.2)

	// 自适应调整阈值
	detector.adjustThreshold(conflictRisk)

	return conflictRisk, conflictRisk > detector.conflictThreshold
}

// adjustThreshold 自适应调整冲突预警阈值
func (detector *LockConflictDetector) adjustThreshold(currentRisk float64) {
	// 简单的自适应调整算法
	// 如果当前风险高于阈值，降低阈值以提高敏感性
	// 如果当前风险低于阈值，提高阈值以降低误报率
	if currentRisk > detector.conflictThreshold {
		detector.conflictThreshold = detector.conflictThreshold * 0.95
	} else {
		detector.conflictThreshold = detector.conflictThreshold * 1.05
	}

	// 确保阈值在合理范围内
	if detector.conflictThreshold > 0.95 {
		detector.conflictThreshold = 0.95
	} else if detector.conflictThreshold < 0.5 {
		detector.conflictThreshold = 0.5
	}
}

// BatchAnalyzeUUIDs 批量分析UUID
func (detector *LockConflictDetector) BatchAnalyzeUUIDs(uuids []UUID) {
	// 并行分析UUID
	var wg sync.WaitGroup
	batchSize := 1000

	for i := 0; i < len(uuids); i += batchSize {
		end := i + batchSize
		if end > len(uuids) {
			end = len(uuids)
		}

		wg.Add(1)
		go func(batch []UUID) {
			defer wg.Done()
			for _, uuid := range batch {
				detector.AnalyzeUUID(uuid)
			}
		}(uuids[i:end])
	}

	wg.Wait()
}

// GetNodeFingerprints 获取所有节点的指纹信息
func (detector *LockConflictDetector) GetNodeFingerprints() map[string]*NodeFingerprint {
	detector.mutex.RLock()
	defer detector.mutex.RUnlock()

	// 创建一个副本返回，避免并发修改
	result := make(map[string]*NodeFingerprint)
	for nodeID, fingerprint := range detector.fingerprintDB {
		// 复制指纹信息
		copyFingerprint := &NodeFingerprint{
			NodeID:           fingerprint.NodeID,
			lastTimestamp:    fingerprint.lastTimestamp,
			count:            fingerprint.count,
		}
		// 复制时间戳跳变幅度
		copyFingerprint.timestampJumps = make([]float64, len(fingerprint.timestampJumps))
		copy(copyFingerprint.timestampJumps, fingerprint.timestampJumps)
		// 复制随机数序列
		copyFingerprint.randomSequences = make([][]byte, len(fingerprint.randomSequences))
		for i, seq := range fingerprint.randomSequences {
			copySeq := make([]byte, len(seq))
			copy(copySeq, seq)
			copyFingerprint.randomSequences[i] = copySeq
		}
		result[nodeID] = copyFingerprint
	}

	return result
}
