package uuid

import (
	"fmt"
	"testing"
	"time"
)

// 测试UUID跨版本时序一致性转换框架
func TestUUIDConversionFramework(t *testing.T) {
	// 生成一个v1 UUID
	v1UUID, err := NewV1()
	if err != nil {
		t.Fatalf("Failed to generate v1 UUID: %v", err)
	}
	fmt.Printf("Original v1 UUID: %s\n", v1UUID.String())

	// 转换为v6
	v6UUID, err := v1UUID.ConvertToV6()
	if err != nil {
		t.Fatalf("Failed to convert v1 to v6: %v", err)
	}
	fmt.Printf("Converted to v6: %s\n", v6UUID.String())

	// 转换回v1
	convertedBackV1, err := v6UUID.ConvertToV1()
	if err != nil {
		t.Fatalf("Failed to convert v6 to v1: %v", err)
	}
	fmt.Printf("Converted back to v1: %s\n", convertedBackV1.String())

	// 验证转换前后的时序一致性
	validator := NewTemporalConsistencyValidator()
	consistent, err := validator.ValidateConversion(v1UUID, convertedBackV1)
	if err != nil {
		t.Fatalf("Failed to validate conversion: %v", err)
	}
	if !consistent {
		t.Fatalf("Conversion from v1 to v6 and back to v1 is not temporally consistent")
	}
	fmt.Println("v1 <-> v6 conversion is temporally consistent")

	// 转换为v7
	v7UUID, err := v1UUID.ConvertToV7()
	if err != nil {
		t.Fatalf("Failed to convert v1 to v7: %v", err)
	}
	fmt.Printf("Converted to v7: %s\n", v7UUID.String())

	// 转换回v1
	convertedBackV1FromV7, err := v7UUID.ConvertToV1()
	if err != nil {
		t.Fatalf("Failed to convert v7 to v1: %v", err)
	}
	fmt.Printf("Converted back to v1 from v7: %s\n", convertedBackV1FromV7.String())

	// 验证转换前后的时序一致性
	consistent, err = validator.ValidateConversion(v1UUID, convertedBackV1FromV7)
	if err != nil {
		t.Fatalf("Failed to validate conversion: %v", err)
	}
	if !consistent {
		t.Fatalf("Conversion from v1 to v7 and back to v1 is not temporally consistent")
	}
	fmt.Println("v1 <-> v7 conversion is temporally consistent")

	// 批量转换测试
	fmt.Println("Testing batch conversion...")
	var uuids []UUID
	for i := 0; i < 100; i++ {
		uuid, err := NewV1()
		if err != nil {
			t.Fatalf("Failed to generate v1 UUID: %v", err)
		}
		uuids = append(uuids, uuid)
	}

	converter := NewUUIDConverter()
	v6Uuids, err := converter.BatchConvert(uuids, Version6)
	if err != nil {
		t.Fatalf("Failed to batch convert v1 to v6: %v", err)
	}
	if len(v6Uuids) != len(uuids) {
		t.Fatalf("Batch conversion failed: expected %d UUIDs, got %d", len(uuids), len(v6Uuids))
	}
	fmt.Printf("Batch converted %d v1 UUIDs to v6\n", len(v6Uuids))
}

// 测试基于UUID的分布式锁冲突检测系统
func TestLockConflictDetectionSystem(t *testing.T) {
	// 创建锁冲突检测器
	detector := NewLockConflictDetector()
	
	// 生成一些UUID来模拟分布式环境
	var uuids []UUID
	for i := 0; i < 1000; i++ {
		uuid, err := NewV1()
		if err != nil {
			t.Fatalf("Failed to generate v1 UUID: %v", err)
		}
		uuids = append(uuids, uuid)
		
		// 模拟不同节点的UUID
		if i%10 == 0 {
			nodeID := make([]byte, 6)
			for j := range nodeID {
				nodeID[j] = byte(i % 256)
			}
			SetNodeID(nodeID)
		}
	}
	
	// 批量分析UUID
	detector.BatchAnalyzeUUIDs(uuids)
	
	// 计算节点ID分布熵
	entropy := detector.CalculateEntropy()
	fmt.Printf("Node ID distribution entropy: %f\n", entropy)
	
	// 预测冲突风险
	risk, isAtRisk := detector.PredictConflictRisk()
	fmt.Printf("Conflict risk: %f, At risk: %t\n", risk, isAtRisk)
	
	// 获取节点指纹
	fingerprints := detector.GetNodeFingerprints()
	fmt.Printf("Number of nodes detected: %d\n", len(fingerprints))
}

// 测试UUID隐式压缩与可逆重构算法
func TestUUIDCompressionAlgorithm(t *testing.T) {
	// 创建压缩器
	compressor := NewCompressor()
	
	// 生成不同版本的UUID
	var uuids []UUID
	for i := 0; i < 100; i++ {
		// 生成v1 UUID
		v1UUID, err := NewV1()
		if err != nil {
			t.Fatalf("Failed to generate v1 UUID: %v", err)
		}
		uuids = append(uuids, v1UUID)
		
		// 生成v4 UUID
		v4UUID, err := NewV4()
		if err != nil {
			t.Fatalf("Failed to generate v4 UUID: %v", err)
		}
		uuids = append(uuids, v4UUID)
		
		// 生成v6 UUID
		v6UUID, err := NewV6()
		if err != nil {
			t.Fatalf("Failed to generate v6 UUID: %v", err)
		}
		uuids = append(uuids, v6UUID)
		
		// 生成v7 UUID
		v7UUID, err := NewV7()
		if err != nil {
			t.Fatalf("Failed to generate v7 UUID: %v", err)
		}
		uuids = append(uuids, v7UUID)
	}
	
	// 批量压缩UUID
	compressedData, err := compressor.BatchCompressUUIDs(uuids)
	if err != nil {
		t.Fatalf("Failed to batch compress UUIDs: %v", err)
	}
	
	// 计算压缩率
	originalSize := len(uuids) * 16 // 每个UUID 16字节
	compressedSize := len(compressedData)
	compressionRatio := (1.0 - float64(compressedSize)/float64(originalSize)) * 100
	fmt.Printf("Original size: %d bytes, Compressed size: %d bytes, Compression ratio: %.2f%%\n", originalSize, compressedSize, compressionRatio)
	
	// 批量解压UUID
	decompressedUUIDs, err := compressor.BatchDecompressUUIDs(compressedData)
	if err != nil {
		t.Fatalf("Failed to batch decompress UUIDs: %v", err)
	}
	
	// 验证解压后的UUID与原始UUID是否一致
	if len(decompressedUUIDs) != len(uuids) {
		t.Fatalf("Decompression failed: expected %d UUIDs, got %d", len(uuids), len(decompressedUUIDs))
	}
	
	for i := range uuids {
		if uuids[i] != decompressedUUIDs[i] {
			t.Fatalf("UUID mismatch at index %d: original=%s, decompressed=%s", i, uuids[i], decompressedUUIDs[i])
		}
	}
	
	fmt.Println("All UUIDs decompressed successfully and match original")
}

// 测试UUID生成环境指纹溯源系统
func TestEnvironmentFingerprintingSystem(t *testing.T) {
	// 创建环境指纹数据库
	db := NewFingerprintDatabase()
	
	// 生成一些UUID用于训练
	var trainingUUIDs []UUID
	var trainingLabels []string
	
	// 模拟不同环境的UUID
	for i := 0; i < 100; i++ {
		// 生成v1 UUID
		v1UUID, err := NewV1()
		if err != nil {
			t.Fatalf("Failed to generate v1 UUID: %v", err)
		}
		trainingUUIDs = append(trainingUUIDs, v1UUID)
		trainingLabels = append(trainingLabels, "Environment-1")
		
		// 生成v7 UUID
		v7UUID, err := NewV7()
		if err != nil {
			t.Fatalf("Failed to generate v7 UUID: %v", err)
		}
		trainingUUIDs = append(trainingUUIDs, v7UUID)
		trainingLabels = append(trainingLabels, "Environment-2")
	}
	
	// 训练模型
	err := db.TrainModel(trainingUUIDs, trainingLabels)
	if err != nil {
		t.Fatalf("Failed to train model: %v", err)
	}
	fmt.Println("Model trained successfully")
	
	// 生成一些测试UUID
	var testUUIDs []UUID
	for i := 0; i < 10; i++ {
		v1UUID, err := NewV1()
		if err != nil {
			t.Fatalf("Failed to generate v1 UUID: %v", err)
		}
		testUUIDs = append(testUUIDs, v1UUID)
		
		v7UUID, err := NewV7()
		if err != nil {
			t.Fatalf("Failed to generate v7 UUID: %v", err)
		}
		testUUIDs = append(testUUIDs, v7UUID)
	}
	
	// 测试溯源功能
	for i, uuid := range testUUIDs {
		environment, similarity, err := db.TraceEnvironment(uuid)
		if err != nil {
			t.Fatalf("Failed to trace environment for UUID %d: %v", i, err)
		}
		fmt.Printf("UUID %d (%s) traced to %s with similarity %.2f\n", i, uuid.String(), environment, similarity)
	}
}

// 测试UUID抗量子攻击增强模块
func TestQuantumResistantUUIDModule(t *testing.T) {
	// 创建抗量子签名器
	signer, err := NewSimpleQuantumResistantSigner()
	if err != nil {
		t.Fatalf("Failed to create quantum resistant signer: %v", err)
	}
	
	// 创建量子安全UUID生成器
	generator := NewQuantumResistantUUIDGenerator(signer)
	
	// 生成量子安全UUID
	qruuid, err := generator.NewQuantumResistantUUID()
	if err != nil {
		t.Fatalf("Failed to generate quantum resistant UUID: %v", err)
	}
	fmt.Printf("Generated quantum resistant UUID: %s\n", qruuid.String())
	
	// 验证量子安全UUID
	valid, err := generator.VerifyQuantumResistantUUID(qruuid)
	if err != nil {
		t.Fatalf("Failed to verify quantum resistant UUID: %v", err)
	}
	if !valid {
		t.Fatalf("Quantum resistant UUID verification failed")
	}
	fmt.Println("Quantum resistant UUID verified successfully")
	
	// 性能测试
	start := time.Now()
	var count int
	for i := 0; i < 10000; i++ {
		_, err := generator.NewQuantumResistantUUID()
		if err != nil {
			break
		}
		count++
	}
	duration := time.Since(start)
	fmt.Printf("Generated %d quantum resistant UUIDs in %v (%.2f per second)\n", count, duration, float64(count)/duration.Seconds())
}

// 运行所有测试
func TestAllFeatures(t *testing.T) {
	fmt.Println("=== Testing UUID Conversion Framework ===")
	TestUUIDConversionFramework(t)
	fmt.Println()
	
	fmt.Println("=== Testing Lock Conflict Detection System ===")
	TestLockConflictDetectionSystem(t)
	fmt.Println()
	
	fmt.Println("=== Testing UUID Compression Algorithm ===")
	TestUUIDCompressionAlgorithm(t)
	fmt.Println()
	
	fmt.Println("=== Testing Environment Fingerprinting System ===")
	TestEnvironmentFingerprintingSystem(t)
	fmt.Println()
	
	fmt.Println("=== Testing Quantum Resistant UUID Module ===")
	TestQuantumResistantUUIDModule(t)
	fmt.Println()
	
	fmt.Println("All tests passed!")
}
