package uuid

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// EnvironmentFingerprint 表示UUID生成环境的指纹
type EnvironmentFingerprint struct {
	// 操作系统类型
	OS string
	// 硬件类型
	Hardware string
	// 网络配置
	Network string
	// 时间戳偏差模式
	TimestampDeviationPattern []float64
	// 随机数序列特征
	RandomSequenceFeatures []float64
}

// FingerprintDatabase 环境指纹数据库
type FingerprintDatabase struct {
	// 已知环境的指纹库
	knownFingerprints map[string]*EnvironmentFingerprint
	// 用于保护knownFingerprints的互斥锁
	mutex sync.RWMutex
}

// NewFingerprintDatabase 创建一个新的环境指纹数据库
func NewFingerprintDatabase() *FingerprintDatabase {
	return &FingerprintDatabase{
		knownFingerprints: make(map[string]*EnvironmentFingerprint),
	}
}

// AddKnownFingerprint 添加已知环境的指纹
func (db *FingerprintDatabase) AddKnownFingerprint(id string, fingerprint *EnvironmentFingerprint) {
	db.mutex.Lock()
	defer db.mutex.Unlock()
	db.knownFingerprints[id] = fingerprint
}

// GetKnownFingerprint 获取已知环境的指纹
func (db *FingerprintDatabase) GetKnownFingerprint(id string) (*EnvironmentFingerprint, bool) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()
	fingerprint, exists := db.knownFingerprints[id]
	return fingerprint, exists
}

// ExtractFingerprint 从UUID中提取环境指纹
func ExtractFingerprint(uuid UUID) (*EnvironmentFingerprint, error) {
	version := uuid.Version()
	if version != 1 && version != 6 && version != 7 {
		return nil, fmt.Errorf("unsupported UUID version for fingerprinting: %d", version)
	}

	fingerprint := &EnvironmentFingerprint{
		TimestampDeviationPattern: make([]float64, 0),
		RandomSequenceFeatures:    make([]float64, 0),
	}

	// 分析时间戳偏差
	if version == 1 || version == 6 {
		ts, err := uuid.Time()
		if err != nil {
			return nil, err
		}
		// 计算时间戳与系统时钟的偏差
		systemTime := int64(time.Now().UnixNano() / 100)
		deviation := float64(ts - systemTime)
		fingerprint.TimestampDeviationPattern = append(fingerprint.TimestampDeviationPattern, deviation)
	} else if version == 7 {
		// 对于v7，使用前48位作为时间戳（毫秒精度）
		timestamp := int64(uuid[0])<<40 | int64(uuid[1])<<32 | int64(uuid[2])<<24 | int64(uuid[3])<<16 | int64(uuid[4])<<8 | int64(uuid[5])
		// 计算时间戳与系统时钟的偏差
		systemTime := time.Now().UnixMilli()
		deviation := float64(timestamp - systemTime)
		fingerprint.TimestampDeviationPattern = append(fingerprint.TimestampDeviationPattern, deviation)
	}

	// 分析随机数序列特征
	if version == 1 || version == 6 {
		// 对于v1和v6，随机部分是时钟序列（14位）
		clockSeq, err := uuid.ClockSequence()
		if err != nil {
			return nil, err
		}
		// 提取时钟序列的特征
		fingerprint.RandomSequenceFeatures = append(fingerprint.RandomSequenceFeatures, float64(clockSeq&0x3fff))
	} else if version == 7 {
		// 对于v7，随机部分是后112位
		random := uuid[6:20]
		// 计算随机部分的熵
		entropy := calculateEntropy(random)
		fingerprint.RandomSequenceFeatures = append(fingerprint.RandomSequenceFeatures, entropy)
		// 计算随机部分的哈希值
		hash := sha256.Sum256(random)
		// 提取哈希值的前几个字节作为特征
		for i := 0; i < 4; i++ {
			fingerprint.RandomSequenceFeatures = append(fingerprint.RandomSequenceFeatures, float64(hash[i]))
		}
	}

	// 基于节点ID分析硬件和网络配置
	if version == 1 || version == 6 {
		nodeID, err := uuid.NodeID()
		if err != nil {
			return nil, err
		}
		// 分析节点ID以推断硬件类型
		fingerprint.Hardware = analyzeHardwareFromNodeID(nodeID)
		// 分析节点ID以推断网络配置
		fingerprint.Network = analyzeNetworkFromNodeID(nodeID)
	}

	// 基于时间戳和随机数序列分析操作系统
	fingerprint.OS = analyzeOSFromFeatures(fingerprint.TimestampDeviationPattern, fingerprint.RandomSequenceFeatures)

	return fingerprint, nil
}

// analyzeHardwareFromNodeID 从节点ID分析硬件类型
func analyzeHardwareFromNodeID(nodeID []byte) string {
	// 简单的硬件类型分析示例
	// 实际应用中可以使用更复杂的算法和数据库
	if len(nodeID) < 3 {
		return "Unknown"
	}

	// 基于OUI（组织唯一标识符）分析硬件制造商
	oui := nodeID[0:3]
	ouiStr := fmt.Sprintf("%02x:%02x:%02x", oui[0], oui[1], oui[2])

	// 简单的OUI到制造商映射
	manufacturers := map[string]string{
		"00:00:00": "Xerox",
		"00:01:02": "3Com",
		"00:02:03": "Apple",
		"00:03:04": "Dell",
		"00:04:05": "HP",
		"00:05:06": "IBM",
		"00:06:07": "Intel",
		"00:07:08": "Microsoft",
		"00:08:09": "Oracle",
		"00:09:0a": "Samsung",
	}

	if manufacturer, exists := manufacturers[ouiStr]; exists {
		return manufacturer
	}

	return "Unknown"
}

// analyzeNetworkFromNodeID 从节点ID分析网络配置
func analyzeNetworkFromNodeID(nodeID []byte) string {
	// 简单的网络配置分析示例
	// 实际应用中可以使用更复杂的算法
	if len(nodeID) < 6 {
		return "Unknown"
	}

	// 检查节点ID是否是随机生成的（v1 UUID的随机节点ID）
	if nodeID[0]&0x02 != 0 {
		return "Random Node ID"
	}

	// 否则，认为是基于MAC地址的节点ID
	return "MAC-based Node ID"
}

// analyzeOSFromFeatures 从特征分析操作系统
func analyzeOSFromFeatures(timestampDeviation []float64, randomFeatures []float64) string {
	// 简单的操作系统分析示例
	// 实际应用中可以使用更复杂的机器学习模型
	if len(timestampDeviation) == 0 || len(randomFeatures) == 0 {
		return "Unknown"
	}

	// 基于时间戳偏差和随机数特征的简单分类
	deviation := timestampDeviation[0]
	entropy := randomFeatures[0]

	if deviation < -1000 || deviation > 1000 {
		// 时间戳偏差较大，可能是嵌入式系统或非标准操作系统
		return "Embedded/Non-standard OS"
	} else if entropy > 7.5 {
		// 随机数熵较高，可能是类Unix系统
		return "Unix-like OS"
	} else {
		// 随机数熵较低，可能是Windows系统
		return "Windows-like OS"
	}
}

// calculateEntropy 计算字节序列的熵
func calculateEntropy(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}

	// 统计字符频率
	freqMap := make(map[byte]int)
	for _, b := range data {
		freqMap[b]++
	}

	// 计算熵
	var entropy float64
	for _, freq := range freqMap {
		prob := float64(freq) / float64(len(data))
		entropy -= prob * math.Log2(prob)
	}

	return entropy
}

// BatchExtractFingerprints 批量提取UUID的环境指纹
func BatchExtractFingerprints(uuids []UUID) ([]*EnvironmentFingerprint, error) {
	var fingerprints []*EnvironmentFingerprint
	var wg sync.WaitGroup
	var mutex sync.Mutex
	var errs []error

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
				fingerprint, err := ExtractFingerprint(uuid)
				if err != nil {
					mutex.Lock()
					errs = append(errs, err)
					mutex.Unlock()
					continue
				}
				mutex.Lock()
				fingerprints = append(fingerprints, fingerprint)
				mutex.Unlock()
			}
		}(uuids[i:end])
	}

	wg.Wait()

	if len(errs) > 0 {
		return nil, fmt.Errorf("errors extracting fingerprints: %v", errs)
	}

	return fingerprints, nil
}

// TrainModel 训练环境溯源模型
func (db *FingerprintDatabase) TrainModel(uuids []UUID, labels []string) error {
	// 提取所有UUID的环境指纹
	fingerprints, err := BatchExtractFingerprints(uuids)
	if err != nil {
		return err
	}

	if len(fingerprints) != len(labels) {
		return fmt.Errorf("mismatched number of fingerprints and labels: %d vs %d", len(fingerprints), len(labels))
	}

	// 训练模型（简单示例，实际应用中可以使用更复杂的机器学习模型）
	// 这里只是将指纹与标签关联起来
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, fingerprint := range fingerprints {
		label := labels[i]
		db.knownFingerprints[label] = fingerprint
	}

	return nil
}

// TraceEnvironment 溯源UUID的生成环境
func (db *FingerprintDatabase) TraceEnvironment(uuid UUID) (string, float64, error) {
	// 提取UUID的环境指纹
	fingerprint, err := ExtractFingerprint(uuid)
	if err != nil {
		return "", 0, err
	}

	db.mutex.RLock()
	defer db.mutex.RUnlock()

	if len(db.knownFingerprints) == 0 {
		return "Unknown", 0, fmt.Errorf("no known fingerprints in database")
	}

	// 寻找最匹配的已知环境
	var bestMatch string
	var highestSimilarity float64

	for id, knownFingerprint := range db.knownFingerprints {
		similarity := calculateFingerprintSimilarity(fingerprint, knownFingerprint)
		if similarity > highestSimilarity {
			highestSimilarity = similarity
			bestMatch = id
		}
	}

	return bestMatch, highestSimilarity, nil
}

// calculateFingerprintSimilarity 计算两个环境指纹的相似度
func calculateFingerprintSimilarity(f1, f2 *EnvironmentFingerprint) float64 {
	if f1 == nil || f2 == nil {
		return 0
	}

	// 计算操作系统相似度
	osSimilarity := 0.0
	if f1.OS == f2.OS {
		osSimilarity = 1.0
	} else if strings.Contains(f1.OS, "Unix") && strings.Contains(f2.OS, "Unix") {
		osSimilarity = 0.5
	} else if strings.Contains(f1.OS, "Windows") && strings.Contains(f2.OS, "Windows") {
		osSimilarity = 0.5
	}

	// 计算硬件相似度
	hardwareSimilarity := 0.0
	if f1.Hardware == f2.Hardware {
		hardwareSimilarity = 1.0
	}

	// 计算网络配置相似度
	networkSimilarity := 0.0
	if f1.Network == f2.Network {
		networkSimilarity = 1.0
	}

	// 计算时间戳偏差模式相似度
	timestampSimilarity := 0.0
	if len(f1.TimestampDeviationPattern) > 0 && len(f2.TimestampDeviationPattern) > 0 {
		// 计算平均偏差
		var avgDeviation1, avgDeviation2 float64
		for _, d := range f1.TimestampDeviationPattern {
			avgDeviation1 += d
		}
		avgDeviation1 /= float64(len(f1.TimestampDeviationPattern))
		for _, d := range f2.TimestampDeviationPattern {
			avgDeviation2 += d
		}
		avgDeviation2 /= float64(len(f2.TimestampDeviationPattern))
		
		// 计算偏差相似度
		timestampSimilarity = 1.0 - math.Abs(avgDeviation1-avgDeviation2)/1000.0
		if timestampSimilarity < 0 {
			timestampSimilarity = 0
		}
	}

	// 计算随机数序列特征相似度
	randomSimilarity := 0.0
	if len(f1.RandomSequenceFeatures) > 0 && len(f2.RandomSequenceFeatures) > 0 {
		// 计算特征向量的余弦相似度
		var dotProduct float64
		var normF1 float64
		var normF2 float64
		
		minLength := len(f1.RandomSequenceFeatures)
		if len(f2.RandomSequenceFeatures) < minLength {
			minLength = len(f2.RandomSequenceFeatures)
		}
		
		for i := 0; i < minLength; i++ {
			dotProduct += f1.RandomSequenceFeatures[i] * f2.RandomSequenceFeatures[i]
			normF1 += math.Pow(f1.RandomSequenceFeatures[i], 2)
			normF2 += math.Pow(f2.RandomSequenceFeatures[i], 2)
		}
		
		if normF1 != 0 && normF2 != 0 {
			randomSimilarity = dotProduct / (math.Sqrt(normF1) * math.Sqrt(normF2))
		}
	}

	// 加权平均相似度
	similarity := (osSimilarity*0.3 + hardwareSimilarity*0.2 + networkSimilarity*0.1 + timestampSimilarity*0.2 + randomSimilarity*0.2)

	return similarity
}
