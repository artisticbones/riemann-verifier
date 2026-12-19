# riemann-verifier

使用 Go 实现的黎曼猜想（Riemann Hypothesis）临界线 $\operatorname{Re}(s) = 1/2$ 非平凡零点数值验证项目，按阶段通过 `looper` Blueprint DAG 模式逐步构建并通过确定性测试门禁与图灵方法认证。

## Blueprint 总览

| Blueprint | 阶段 | 目的 | 涉及定理 / 数学工具 | 关键验证里程碑 | DAG 节点 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| [BLUEPRINT.yaml](BLUEPRINT.yaml) | Phase 1 | 搭建临界线求值与求根基础设施 | 黎曼-西格尔 $\theta(t)$、Hardy $Z(t)$ 黎曼-西格尔公式（含 Gabcke 余项积分）、介值定理（Bolzano 定理） | 定位前 5 个非平凡零点（`14.1347251417` ~ `32.9350615877`） | `N1_THETA`, `N2_ROOT`, `N3_ZETA`, `N4_FINDER` |
| [BLUEPRINT_1000.yaml](BLUEPRINT_1000.yaml) | Phase 2 | 引入格拉姆点与图灵方法，证明前 1,000 零点无遗漏 | 格拉姆点定义、格拉姆定律（及其失效点）、图灵方法（Turing's Method）零点计数夹逼认证 | 验证 $g_{126}$ 首次失效；认证 `[0, 1420]` 内恰好 1,000 个零点（$\gamma_{1000} \approx 1419.422480946$） | `N5_GRAM`, `N6_TURING` |
| [BLUEPRINT_10000.yaml](BLUEPRINT_10000.yaml) | Phase 3 | 处理更大高度下的格拉姆块与紧邻零点对，并发认证前 10,000 零点 | 格拉姆块（Gram Block）、Lehmer 现象（紧邻零点对）、自适应细分 + 图灵方法 | `0..1000` 精确 42 次失效；定位首个 Lehmer 对（`#6709/#6710`，`7005.062866 / 7005.100565`）；认证 `[0, 9878.0]` 内全部 10,000 个零点（$\gamma_{10000} \approx 9877.782654$） | `N7_GRAMBLOCK`, `N8_LEHMER`, `N9_CERTIFY10K` |

---

## 各 Blueprint 详细说明

### 1. `BLUEPRINT.yaml`（`riemann-zero-verifier`，Phase 1）

**要干什么**：从零实现计算临界线零点所需的四个基础包（`pkg/theta`、`pkg/root`、`pkg/zeta`、`pkg/finder`），支持并发扫描指定区间内的非平凡零点。

**涉及的定理与数学公式**：
- **黎曼-西格尔 Theta 函数（Riemann–Siegel $\theta$ function）**：
  $$\theta(t) = \operatorname{Im}\log\Gamma\!\left(\frac{1}{4} + \frac{it}{2}\right) - \frac{t}{2}\log\pi$$
  通过 $\Gamma(z+1)=z\Gamma(z)$ 移位后使用 Stirling 渐近展开（保留到 $z^{-11}$）计算连续分支，在 $t \ge 10$ 时误差控制在 $10^{-9}$ 以内。
- **黎曼-西格尔公式与 Hardy $Z$ 函数**：
  $$Z(t) = e^{i\theta(t)}\zeta\!\left(\frac{1}{2} + it\right) = 2\sum_{n=1}^{m}\frac{\cos(\theta(t) - t\ln n)}{\sqrt{n}} + R(t), \quad m = \left\lfloor\sqrt{\frac{t}{2\pi}}\right\rfloor$$
  $Z(t)$ 是实值偶函数，其零点与 $\zeta(1/2 + it)$ 的零点完全重合。余项 $R(t)$ 采用 Gabcke 给出的完整积分路径数值求积，避免低高度下仅保留 $C_0$ 项的精度不足。
- **介值定理（Intermediate Value Theorem / Bolzano 定理）**：
  若连续实函数 $Z(t)$ 在区间端点异号（$Z(a)\cdot Z(b) < 0$），则 $(a, b)$ 内至少存在一个实零点。`pkg/root.Bisect` 利用二分法将变号区间收敛到指定容差。

**DAG 依赖**：`N1_THETA` 与 `N2_ROOT` 并发 → `N3_ZETA`（依赖 `N1_THETA`）→ `N4_FINDER`（依赖 `N2_ROOT`、`N3_ZETA`）。

---

### 2. `BLUEPRINT_1000.yaml`（`riemann-1000-turing`，Phase 2）

**要干什么**：解决单纯步长扫描“只能证明找到的都是零点、无法证明没有漏检零点”的问题。基于 `pkg/gram` 与 `pkg/turing` 对前 1,000 个零点做出严格完整性认证。

**涉及的定理与数学公式**：
- **格拉姆点（Gram Point）**：满足 $\theta(g_n) = n\pi$ 的正实数 $g_n$（$n \ge 0$），其中 $\theta(t)$ 在 $t \ge 10$ 后严格单调递增，例如 $g_0 \approx 17.845599540411$、$g_1 \approx 23.170282701246$、$g_{1000} \approx 1421.25638903275$。
- **格拉姆定律（Gram's Law）**：经验规律 $(-1)^n Z(g_n) > 0$（即相邻格拉姆点处 $Z(t)$ 交替变号，意味着每个格拉姆区间内倾向于恰好有一个零点）。但它**不是严格定理**——测试明确校验了历史上的**首次失效点** $g_{126} \approx 282.454720823462$（偶数下标却有 $Z(g_{126}) < 0$）以及奇数下标失效点 $g_{211}$（$Z(g_{211}) \approx 0.38289 > 0$）。
- **图灵方法（Turing's Method）**：利用临界带幅角原理给出的零点计数公式 $N(T) = \frac{\theta(T)}{\pi} + 1 + S(T)$，配合好格拉姆点构成的格拉姆块与误差项 $S(T)$ 的积分平均界（Turing 界），在目标高度 $t_{\max}$ 两侧建立零点总数下界与上界；仅当两界相等且变号区间互不重叠时，才判定 `[0, tMax]` 内没有遗漏任何零点。

**DAG 依赖**：`N5_GRAM` → `N6_TURING`。

> 说明：本仓库主干分支名为 `master`；`BLUEPRINT_1000.yaml` 中保留了历史 `base_branch: "main"` 字段，如需在当前分支直接重跑可改为 `"master"`。

---

### 3. `BLUEPRINT_10000.yaml`（`riemann-10000-lehmer`，Phase 3）

**要干什么**：在更高区间 `[0, 9878.0]`（前 10,000 个零点）上，固定步长扫描可能跳过间距极小的零点对。本 Blueprint 实现格拉姆块划分（`pkg/gramblock`）、自适应细分求根与紧邻对检测（`pkg/lehmer`）以及并发认证（`pkg/certify`）。

**涉及的定理与数学公式**：
- **格拉姆块（Gram Block）与坏格拉姆点包裹**：从好格拉姆点 $g_a$ 出发到下一个好格拉姆点 $g_b$ 构成区间 $[g_a, g_b]$（长度为 $b-a$）。当中间出现坏格拉姆点（如 $g_{126}$）时，会被合并进长度 $\ge 2$ 的块中（例如 `[g_125, g_127]` 包裹 `g_126`）。测试同时验证了 `0..1000` 范围内精确存在 **42 次**格拉姆定律失效。
- **Lehmer 现象（Lehmer Pair）**：指一对极其接近的连续非平凡零点，其间 $|Z(t)|$ 的局部峰值非常小，几乎与零轴相切而不穿越（历史上曾被用来警示“若某对零点无法再穿越零轴，则会成为黎曼猜想的反例”）。本阶段精确定位并验证了历史上**首个 Lehmer 对**：第 `#6709` / `#6710` 个零点（0-based 下标 `6708`），位置约 `7005.062866` 与 `7005.100565`，间距约 `0.0377`，其间 $\max |Z(t)| < 0.01$（实际约 `0.00397`）。
- **自适应细分 + 图灵方法并发认证**：按格拉姆块并发分配任务，若某块检测到的变号零点数少于预期，则通过折半细分（`RefineBlock`）重新隔离紧邻零点对；汇总排序后再次调用 `turing.VerifyRange` 严格认证 `[0, 9878.0]` 内恰好存在 **10,000** 个非平凡零点（$\gamma_{10000} \approx 9877.782654$），且全程通过 `-race` 数据竞争检测。

**DAG 依赖**：`N7_GRAMBLOCK` 与 `N8_LEHMER` 并发 → `N9_CERTIFY10K`（依赖 `N7_GRAMBLOCK`、`N8_LEHMER`）。

---

## 验证方法

```bash
go vet ./...
go test -race -count=1 ./...
```

Windows（MinGW-w64 GCC）环境下若 `go test -race` 触发 TSan `error code: 87`，需追加链接器参数关闭高熵 ASLR：

```bash
go test -race -ldflags=-extldflags=-Wl,--disable-high-entropy-va,--disable-dynamicbase -count=1 ./...
```
