// 当前代码所属包：和 abigen 生成的绑定代码包名保持一致
package CounterAbiGen

import (
	"context"  // 上下文：用于超时、取消请求、生命周期控制
	"fmt"      // 标准输入输出，打印日志
	"log"      // 日志工具，出错直接终止程序
	"math/big" // 以太坊数值专用包，uint256 大数必须用 *big.Int
	"strings"  // 字符串处理，去掉私钥前缀 0x
	"time"     // 时间相关，用于设置等待超时

	// Geth 绑定库：合约调用、交易签名、交易等待
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	// 以太坊通用工具：地址、哈希、字节转换
	"github.com/ethereum/go-ethereum/common"
	// 加密库：解析十六进制私钥为 ECDSA 签名密钥
	"github.com/ethereum/go-ethereum/crypto"
	// 以太坊 RPC 客户端：连接本地/远程节点
	"github.com/ethereum/go-ethereum/ethclient"
)

// PrintCounter 完整演示：连接Anvil节点 → 读取计数器 → 调用合约自增方法 → 校验结果
func PrintCounter() {
	// ===================== 1. 连接本地 Anvil 私有链节点 =====================
	// RPC 节点地址：必须带 http 协议头，ethclient 标准要求
	rpc := "http://127.0.0.1:8545"
	// Dial：建立和以太坊节点的 RPC 连接
	client, err := ethclient.Dial(rpc)
	if err != nil {
		// 连接失败，打印错误并退出程序
		log.Fatalf("连接节点失败: %v", err)
	}
	// 函数结束时自动关闭节点连接，释放资源
	defer client.Close()
	fmt.Println("✅ 已连接本地 Anvil 节点")

	// ===================== 2. 定义合约部署地址 =====================
	// 将十六进制字符串地址转为以太坊专用 Address 类型
	contractAddr := common.HexToAddress("0x5FbDB2315678afecb367f032d93F642f64180aa3")

	// ===================== 3. 绑定合约实例（核心：关联代码与链上合约） =====================
	// NewCounter：abigen 自动生成的构造函数
	// 作用：把 节点连接 + 合约地址 绑定，得到可直接调用合约方法的对象
	counter, err := NewCounter(contractAddr, client)
	if err != nil {
		log.Fatalf("绑定合约失败: %v", err)
	}

	// ===================== 4. 调用合约读方法 number()（查询计数器值） =====================
	// &bind.CallOpts{}：调用只读方法的配置（空配置即可）
	// Number() 对应 Solidity 里的 view 函数：纯查询，不消耗Gas、不发交易
	num, err := counter.Number(&bind.CallOpts{})
	if err != nil {
		log.Fatalf("读取计数器失败: %v", err)
	}
	fmt.Printf("📊 自增前，计数器值：%d\n", num)

	// ===================== 5. 构造交易签名器（发送交易必须签名） =====================
	// Anvil 内置默认测试私钥
	privKeyHex := "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	// 本地 Anvil 链 ID：固定 31337，签名时必须指定，防止重放攻击
	chainID := big.NewInt(31337)

	// 去掉私钥开头的 0x 前缀
	rawKey := strings.TrimPrefix(privKeyHex, "0x")
	// 将十六进制私钥字符串 → ECDSA 加密私钥对象（以太坊签名标准密钥）
	privKey, err := crypto.HexToECDSA(rawKey)
	if err != nil {
		log.Fatalf("解析私钥失败: %v", err)
	}

	// 根据私钥 + 链ID 创建交易签名器 TransactOpts
	// 所有「修改链上数据」的交易，都需要这个签名器
	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		log.Fatalf("创建签名器失败: %v", err)
	}

	// 设置交易最大 Gas 上限：防止合约执行消耗过多费用
	auth.GasLimit = 300000
	// 向节点查询当前推荐 Gas 价格，自动适配网络
	auth.GasPrice, _ = client.SuggestGasPrice(nil)

	// ===================== 6. 调用合约写方法 increment()（计数器+1，发送链上交易） =====================
	// Increment() 对应 Solidity nonpayable 函数：修改链状态，需要签名、消耗Gas
	// 返回 tx：已签名并发送到节点的交易对象
	tx, err := counter.Increment(auth)
	if err != nil {
		log.Fatalf("调用 increment 失败: %v", err)
	}
	// 打印交易哈希，可在区块浏览器/Anvil 日志中查询这笔交易
	fmt.Printf("📤 交易已发送，哈希：%s\n", tx.Hash().Hex())

	// ===================== 7. 等待交易上链确认（重点） =====================
	// 创建带 30 秒超时的上下文：避免无限阻塞等待
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	// 函数结束自动释放上下文资源
	defer cancel()

	// WaitMined：阻塞等待交易被矿工打包进区块
	// 参数1 ctx：控制超时/取消；参数2 client：节点连接；参数3 tx：待确认交易
	// 返回 receipt：交易回执，包含交易执行状态、Gas消耗、日志等信息
	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		log.Fatalf("等待上链失败: %v", err)
	}

	// receipt.Status == 1 代表合约执行成功；0 代表执行失败/回滚
	if receipt.Status != 1 {
		log.Fatal("❌ 交易执行失败，合约未执行")
	}
	fmt.Println("✅ 交易上链成功")

	// ===================== 8. 再次查询计数器，验证自增效果 =====================
	newNum, err := counter.Number(&bind.CallOpts{})
	if err != nil {
		log.Fatalf("读取计数器失败: %v", err)
	}
	fmt.Printf("📊 自增后，计数器值：%d\n", newNum)
}
