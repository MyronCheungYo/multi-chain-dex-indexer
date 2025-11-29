
---

# 📄 **README.md**

```markdown
# Multi-Chain DEX Indexer（ETH / BSC / Polygon / Solana）

本项目是一个**基于 Golang 的生产级多链 DEX 数据索引器**，用于从 EVM 链和 Solana 链抓取交易数据，解析 Swap / LP 行为，并将标准化后的事件统一发布到 **Kafka**。

所有下游服务通过 Kafka 进行解耦，再通过独立 Consumer 将数据写入：

- **InfluxDB（时间序列）**
- **Redis（缓存 & Offset）**
- **ClickHouse / MySQL（可选）**

本项目采用：

- **多链适配器（Chain Adapter）**
- **策略模式（Handler Engine）**
- **解耦式事件驱动架构**

是 Web3 数据工程常用的生产级方案。

---

# 🚀 整体架构

+------------------------+
RPC → → | Indexer (Parser) |
(4链) |-------------------------|
| - 区块/slot 拉取 |
| - 转换为 TxContext |
| - 调用 Handler |
| - 输出标准事件 |
+-----------+-------------+
|
Kafka Producer
|
v
+--------+--------+
| Kafka |
+--------+--------+
|
+-------------------+--------------------------+
| | |
+--+---------+ +-----+---------+ +---------+------+
| InfluxDB | | Redis | | 其他存储（可选）|
| Consumer | | Consumer | | CH / MySQL 等 |
+------------+ +---------------+ +------------------+


---

# 🌐 支持的链与协议

### 🟦 EVM：ETH / BSC / Polygon  
- Uniswap V2  
- Uniswap V3  
- PancakeSwap V2  
- QuickSwap（Polygon）  

### 🟪 Solana  
- Raydium Swap  

---

# 🧰 技术特点

### ✔ 多链统一 TxContext 模型  
### ✔ 策略模式（Handler 可插拔）  
### ✔ Kafka 作为主输出管道  
### ✔ InfluxDB + Redis 由独立 Consumer 写入  
### ✔ Solana inner instruction 解析  
### ✔ EVM logs → 标准化事件转换  

---

# 📦 项目结构
multi-chain-dex-indexer/
├── cmd/
│ ├── indexer/ # 解析并发送 Kafka 的 Producer
│ ├── consumer_influx/ # 消费并写入 InfluxDB
│ └── consumer_redis/ # 消费并写入 Redis
├── internal/
│ ├── chain/ # 四链适配器
│ ├── fetcher/ # RPC 交互
│ ├── parser/ # 转换为 TxContext
│ ├── engine/ # Handler Engine
│ ├── handlers/ # 各 DEX 的解析器
│ ├── storage/ # Kafka/Influx/Redis
│ └── api/ # 查询服务
├── abi/
├── solana_programs/
├── configs/
│ └── config.yaml
└── README.md

