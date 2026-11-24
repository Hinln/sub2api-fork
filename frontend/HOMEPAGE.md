# 浅色首页（HomeView）二次开发说明

把仓库内置的 `/home` 首页改成了浅色（paper + ink + 品牌蓝），并补齐了从产品价值到接入步骤的完整结构。
改动只涉及三个文件，控制台、登录页等其他页面的主题不受影响。

## 改了什么

| 文件 | 说明 |
| --- | --- |
| `frontend/src/views/HomeView.vue` | 默认首页整页重写：浅色视觉、8 个区块、代码示例、FAQ、复制与折叠交互；`home_content` / `compact_home_enabled` 两种既有模式保持原样 |
| `frontend/src/i18n/locales/zh/landing.ts` | 新增 `home.nav / heroLine* / bench / compat / steps / faq / featuresTitle` 等文案 |
| `frontend/src/i18n/locales/en/landing.ts` | 同上，中英 key 保持完全一致（`pnpm check:i18n` 会校验） |

原先的深色首页（terminal 动画那版）被替换；如果还需要它，`git checkout HEAD -- frontend/src/views/HomeView.vue` 即可回退。

## 视觉基调

- **底色** `#fafaf8`（暖白纸感），卡片 `#ffffff`，分割线 `#e4e7e0`
- **主色** `#365cf5`（与原首页、Logo 的蓝色一致），辅色 `#eef1ff`
- 字体走系统栈（Inter → Segoe UI → 苹方 / 微软雅黑），不加载外部字体，国内访问无额外请求
- 首页强制浅色：页面内不使用 `dark:` 变体，根节点声明 `color-scheme: light`，所以即使用户在控制台切到深色，首页仍是浅色
- 所有设计令牌集中在 `HomeView.vue` 的 `.vxl { --paper … --blue }`，改一处即可换肤

> 注：`/home` 的浅色是硬约束；如果以后想让它跟随主题，把 `--paper/--ink/...` 换成 `var(--tw-*)` 并补 `:global(.dark)` 覆盖即可。

## 页面结构

1. 导航（Logo、5 个锚点、中英切换、登录、立即开始）
2. Hero：主张 + 双 CTA + 可复制的代码示例窗（cURL / Python 切换、一键复制）
3. 客户端兼容条：Claude Code、Cursor、Cline、Cherry Studio、OpenAI/Anthropic SDK
4. 能力区：一键接入、稳定可靠、按量付费 + 双协议端点条
5. 接入步骤：注册 → 创建 Key → 替换 base_url，附端点复制卡片
6. 对比表：官方订阅 vs 本平台（移动端自动改成带标签的堆叠卡片）
7. 支持的模型：Claude / GPT / Gemini / Antigravity / 更多
8. FAQ（原生 `<details>`，键盘可用）+ 底部 CTA + 页脚

## 本地预览

```bash
cd frontend
pnpm install            # 首次
pnpm dev                # http://localhost:3000
```

默认代理到 `http://localhost:8080`（后端）。没有后端时首页仍可渲染，只是站点名、Logo 会退回默认值。

本次预览为了让页面带上真实品牌，额外起了一个**只读**代理（仓库外，`tools/sub2api-dev-proxy.js`）：
它把 GET 请求转发到线上站点，并清空 `home_content`，这样内置首页才会显示。前端通过 `.env.development.local` 指过去：

```
VITE_DEV_PORT=3100
VITE_DEV_PROXY_TARGET=http://127.0.0.1:8080
VITE_PUBLIC_API_BASE=https://api.vexlune.com   # 仅用于代码示例里的展示地址
```

`.env.development.local` 只影响 dev 模式，已被 `.gitignore` 忽略，不会进仓库。

## 上线注意事项

1. **清空后台的「自定义首页内容」**：当前线上站点在 `设置 → 首页` 里配置了 `home_content`（一整页 HTML），它会优先于内置首页渲染。要用这版首页，需要把该字段清空、或把 `compact_home_enabled` 保持关闭。
2. `pnpm build` 会把产物输出到 `backend/internal/web/dist`，随后端一起发布。
3. 代码示例里的域名默认取 `window.location.origin`；如果 API 与前端不同域，设置构建期变量 `VITE_PUBLIC_API_BASE`。

## 校验

```bash
pnpm typecheck                                    # vue-tsc 0 error
pnpm vitest run src/views/__tests__/HomeView.compact.spec.ts src/i18n/__tests__/localeKeyCompleteness.spec.ts
pnpm check:i18n
```

现有 `HomeView.compact.spec.ts` 覆盖的三条路径（custom HTML、iframe、compact、默认首页）全部通过。
