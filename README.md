# 五子棋（崇仁坊地下棋局）

QQ 群聊机器人插件，用 Go 编写，编译为 32 位 Windows DLL 后由宿主「蜜蜂」加载。
一个插件里塞进了 14 种群玩法和一整套统计、明细、续局、推送体系——名字叫五子棋，实际是个棋牌游戏厅。

- 作者：pzzx2015
- 版本：1.0.0
- 平台：Windows / 386

## 玩法

| 类别 | 玩法 |
| --- | --- |
| 棋类 | 五子棋、中国象棋、国际象棋、围棋（9/13/19 路）、走兽棋、翻翻军棋 |
| 轻量 | 井字棋、飞行棋、饮酒挑战 |
| 桌游 | 大富翁（普通局）、高级大富翁（抵押、赎回、拆房、拍卖、玩家间交易） |
| 飞机头 | 普通飞机头、飞机头比赛版（独立权限、私聊布阵与题库审核） |
| 其他 | 扫雷（双图／积分，两档尺寸）、数字炸弹（2–6 人、六档数字区间） |

## 核心设计

- **活跃桌隔离**：每玩法／每机器人／每群最多一桌；进入准备或对局即独占，自动取消其他桌。
- **状态持久化**：桌况写入 `gomoku_daily.db` 的 `_live_tables` bucket，锁内先落盘后发布，结算与统计同事务。
- **异常恢复**：正常停用暂停计时；异常退出按最近 5 秒检查点续计，已过期桌给短暂宽限，不补发旧提醒。
- **主动推送**：不依赖旧消息 ID，失败不影响裁定；群管／群主可用「推送自检」验证链路。
- **图片渲染**：`fogleman/gg` + `disintegration/imaging` 本地绘制，PNG/JPEG 编码带缓存，发送后清理临时文件。
- **消息投递**：Markdown 单条图文优先，支持真实 @、按钮与 CMD，失败按级降级。

## 数据目录

运行期数据存放在 `plugin_data\五子棋`，其中包含隐藏答案与群存档。
**更新或重装 DLL 时必须保留该目录**，否则续局与统计会丢失。

## 文件结构

```
plugin_main.go          插件入口、元数据、指令路由
gomoku_game.go          锁内引擎与对局主流程
gomoku_active*.go       活跃桌、计时、推送
gomoku_save_state.go    存档与恢复
gomoku_delivery.go      Markdown / @ / 按钮投递
gomoku_stats*.go        今日／昨日统计
gomoku_detail*.go       明细与长消息分段
board_specs.go          棋盘规格
market_*.go             大富翁（含高级局规则、地产金融）
plane_*.go              飞机头与比赛版
mine_*.go  bomb_*.go    扫雷、数字炸弹
xiangqi_/weiqi_/western_/jungle_/extra_*.go  其余棋类
settings*.go            后台设置与主人权限
```

## 构建

```bash
GOOS=windows GOARCH=386 CGO_ENABLED=1 go build -buildmode=c-shared -o 五子棋.dll
```

依赖：`github.com/fogleman/gg`、`github.com/disintegration/imaging`、`github.com/golang/freetype`。

## 状态

源码通过 Windows 32 位编译检查，尚未生成 DLL、未做真机验证。
补丁与回归清单见 `.beecraft/memory.md`。
