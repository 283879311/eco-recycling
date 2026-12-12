/**
 * 登录页改版：终端主视觉 → 政策公益主视觉
 * ------------------------------------------------------------------
 * 只在本地 index.vue 上做整块替换，跑完再传回远程。
 * 每个替换都断言「命中且仅命中一次」，锚点漂移就立刻停，不会改半截。
 */
const fs = require('fs');
const path = require('path');

const FILE = path.join(__dirname, 'index.vue');
let src = fs.readFileSync(FILE, 'utf8');

function cut(startAnchor, endAnchor, next, label) {
  const a = src.indexOf(startAnchor);
  if (a < 0) throw new Error('起始锚点未命中: ' + label);
  const b = src.indexOf(endAnchor, a);
  if (b < 0) throw new Error('结束锚点未命中: ' + label);
  if (src.indexOf(startAnchor, a + 1) >= 0) throw new Error('起始锚点重复: ' + label);
  src = src.slice(0, a) + next + src.slice(b);
  console.log('OK  ' + label);
}

function sub(from, to, label) {
  const n = src.split(from).length - 1;
  if (n !== 1) throw new Error(label + ' 命中 ' + n + ' 次');
  src = src.replace(from, to);
  console.log('OK  ' + label);
}

// ── 1. 左侧模板 ────────────────────────────────────────────
const TPL = `    <!--
      左侧主视觉：政策公益叙事。

      这一页面向街道、物业、回收企业的管理者（居民走小程序），所以文案只讲
      「平台在做什么、依据什么」，不写劝居民投放的话。
      图形全部用 CSS + 内联 SVG 绘制，不引入图片：社区实景照片涉及场地与
      肖像授权，未经许可不能拿来做登录页背景。
    -->
    <div class="stage">
      <div class="stage-glow" />

      <header class="stage-head">
        <span class="brand">{{ $t('login.hero.brand') }}</span>
        <span class="brand-badge">{{ $t('login.hero.badge') }}</span>
        <span class="stage-ver">v{{ version }}</span>
      </header>

      <div class="stage-main">
        <p class="hero-eyebrow">{{ $t('login.hero.eyebrow') }}</p>
        <h2 class="hero-title">
          {{ $t('login.hero.titleLine1') }}<br>
          <span class="hero-accent">{{ $t('login.hero.titleLine2') }}</span>
        </h2>
        <p class="hero-sub">{{ $t('login.hero.subtitle') }}</p>

        <!-- 三个要点对应平台的三件事：在哪投、谁来运、运去哪 -->
        <ul class="points">
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M12 21s7-5.6 7-11a7 7 0 1 0-14 0c0 5.4 7 11 7 11z" />
                <circle cx="12" cy="10" r="2.6" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.spotTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.spotDesc') }}</span>
            </span>
          </li>
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M3 16V6h11v10" />
                <path d="M14 9h4l3 3.2V16h-3" />
                <circle cx="7" cy="18" r="1.9" />
                <circle cx="17.5" cy="18" r="1.9" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.haulTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.haulDesc') }}</span>
            </span>
          </li>
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20 11A8 8 0 0 0 6.4 6.4L4 9" />
                <path d="M4 4v5h5" />
                <path d="M4 13a8 8 0 0 0 13.6 4.6L20 15" />
                <path d="M20 20v-5h-5" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.recycleTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.recycleDesc') }}</span>
            </span>
          </li>
        </ul>
      </div>

      <footer class="stage-foot">
        <p class="foot-note">{{ $t('login.hero.footNote') }}</p>
        <a v-if="icp" href="https://beian.miit.gov.cn" target="_blank" class="icp">{{ icp }}</a>
      </footer>
    </div>

`;

cut(
  '    <!-- 左侧：以启动 go-admin 的真实终端序列作为主视觉 -->',
  '    <!-- 右侧：登录表单 -->',
  TPL,
  '左侧模板'
);

// ── 2. 表单区补手机端紧凑主视觉 + 账号归属提示 ─────────────
sub(
  `      <div class="form-box">
        <h1 class="panel-title">{{ sysInfo && sysInfo.sys_app_name || 'go-admin' }}</h1>
        <p class="panel-sub">{{ $t('login.subtitle') }}</p>`,
  `      <div class="form-box">
        <!-- 767px 以下左侧主视觉整体隐藏，这里补一条紧凑版，
             否则手机端只剩一个登录框，看不出这是什么平台 -->
        <div class="mobile-hero">
          <p class="mobile-hero__eyebrow">{{ $t('login.hero.eyebrowShort') }}</p>
          <h2 class="mobile-hero__title">{{ $t('login.hero.titleMobile') }}</h2>
        </div>
        <h1 class="panel-title">{{ sysInfo && sysInfo.sys_app_name || 'go-admin' }}</h1>
        <p class="panel-sub">{{ $t('login.subtitle') }}</p>
        <p class="panel-hint">{{ $t('login.accountHint') }}</p>`,
  '表单区头部'
);

// ── 3. 脚本：去掉 Gopher ──────────────────────────────────
sub(`import Gopher from '@/components/Gopher'\n`, '', '删除 Gopher import');
sub(`  components: { Gopher, LangSelect },`, `  components: { LangSelect },`, '删除 Gopher 注册');

// ── 4. 左侧样式整体替换 ───────────────────────────────────
const CSS = `/* ── 左：政策公益主视觉 ─────────────────────── */
.stage {
  position: relative;
  width: 72%;
  display: flex;
  flex-direction: column;
  padding: 44px 56px 40px;
  // 深绿取自绿化市容的行业色；压暗到 #0a3325 一带，高饱和绿会显得廉价
  background: linear-gradient(160deg, #0a3325 0%, #14624a 58%, #092b20 100%);
  overflow: hidden;
}

// 两处青绿光晕给深色块一点纵深；不裁边，所以不设 border-radius
.stage-glow {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(52% 46% at 86% 66%, rgba(74, 222, 155, 0.2) 0%, transparent 70%),
    radial-gradient(46% 42% at 12% 18%, rgba(45, 212, 191, 0.12) 0%, transparent 68%);
  pointer-events: none;
}

.stage-head {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.6px;
  color: #fff;
}

// 自我定位用的文字徽标。刻意不放任何政府徽章或局徽——那是冒用。
.brand-badge {
  padding: 2px 8px;
  border: 1px solid rgba(255, 255, 255, 0.28);
  border-radius: 4px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.82);
}

.stage-ver {
  margin-left: auto;
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.4);
}

/* 主区纵向：眉标 → 标题 → 说明 → 三个要点 */
.stage-main {
  position: relative;
  display: flex;
  flex-direction: column;
  max-width: 640px;
  margin: auto 0;
}

.hero-eyebrow {
  margin: 0 0 18px;
  font-size: 12.5px;
  letter-spacing: 1.4px;
  color: rgba(167, 243, 208, 0.92);
}

.hero-title {
  margin: 0;
  font-size: clamp(30px, 3.2vw, 46px);
  line-height: 1.3;
  font-weight: 700;
  letter-spacing: 0.6px;
  color: #fff;
}

.hero-accent { color: #6ee7b7; }

.hero-sub {
  margin: 20px 0 0;
  max-width: 560px;
  font-size: 14px;
  line-height: 1.95;
  color: rgba(255, 255, 255, 0.72);
}

.points {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin: 34px 0 0;
  padding: 0;
  list-style: none;
}

.point {
  display: flex;
  gap: 10px;
  padding: 15px 15px 17px;
  border: 1px solid rgba(255, 255, 255, 0.13);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.055);
}

.point-icon {
  flex: 0 0 22px;
  color: #6ee7b7;

  svg { display: block; width: 22px; height: 22px; }
}

.point-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.point-title {
  font-size: 14px;
  font-weight: 600;
  color: #fff;
}

.point-desc {
  font-size: 12.5px;
  line-height: 1.65;
  color: rgba(255, 255, 255, 0.62);
}

.stage-foot {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.foot-note {
  margin: 0;
  font-size: 12.5px;
  color: rgba(255, 255, 255, 0.55);
}

.icp {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.36);
  text-decoration: none;

  &:hover { color: rgba(255, 255, 255, 0.6); }
}

`;

cut('/* ── 左：终端主视觉 ─────────────────────────── */', '/* ── 右：表单 ─────────────────────────────── */', CSS, '左侧样式');

// ── 5. 表单副标题间距 + 账号提示 ───────────────────────────
sub(
  `.panel-sub {
  margin: 0 0 30px;
  font-size: 13px;
  color: var(--ga-text-2);
}`,
  `.panel-sub {
  margin: 0 0 6px;
  font-size: 13px;
  color: var(--ga-text-2);
}

/* 账号归属：这页只给管理方用，居民拿不到账号，先说清楚省得白试 */
.panel-hint {
  margin: 0 0 26px;
  font-size: 12px;
  color: var(--ga-text-2);
}

/* 手机端紧凑主视觉，只在 767px 以下出现 */
.mobile-hero { display: none; }
.mobile-hero__eyebrow {
  margin: 0 0 6px;
  font-size: 11px;
  letter-spacing: 0.6px;
  color: #0f7a58;
}
.mobile-hero__title {
  margin: 0 0 18px;
  font-size: 21px;
  line-height: 1.35;
  font-weight: 700;
  color: var(--ga-text-1);
}`,
  '副标题间距与账号提示'
);

// ── 6. 响应式 ─────────────────────────────────────────────
sub(
  `// 再窄下去终端会被挤到需要频繁折行，此时宁可让出吉祥物
@media (max-width: 1120px) {
  .mascot { display: none; }
  .term { flex: 1 1 auto; }
}`,
  `// 舞台变窄后三列卡片会被压成竖条，改成单列堆叠
@media (max-width: 1120px) {
  .hero-title { font-size: 34px; }
  .hero-sub { font-size: 13.5px; }
  .points { grid-template-columns: 1fr; }
  .point { padding: 12px 14px 13px; }
}`,
  '1120 断点'
);

sub(
  `  .stage-main { margin: 20px 0; }
  .term-body { font-size: 12px; line-height: 1.9; }
  .stage-foot { display: none; }`,
  `  .stage-main { margin: 20px 0; }
  // 全宽堆叠时宽度回来了，三列卡片可以并排
  .points { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .hero-title { font-size: 30px; }
  .stage-foot { display: none; }`,
  '860 断点'
);

sub(
  `@media (max-width: 767px) {
  // The whole panel, not just the terminal. Once the terminal goes, what is
  // left is a wordmark -- and the form already opens with the same name and a
  // line explaining the page. Saying it twice in 375px is worse than not
  // branding the screen at all.
  .stage { display: none; }

  .panel { padding: 28px 24px 32px; }
}`,
  `@media (max-width: 767px) {
  // 手机上左侧主视觉让位给表单：375px 宽塞不下标题和三个要点，
  // 硬留会把登录按钮顶出首屏（tests/e2e/mocked/login.spec.ts 量过）。
  // 政策信息压缩成 .mobile-hero 两行，放在表单上方。
  .stage { display: none; }
  .mobile-hero { display: block; }

  .panel { padding: 26px 24px 32px; }
}`,
  '767 断点'
);

// 终端动画没了，减少动效偏好这块整块删除
sub(
  `/* 尊重系统的减少动效偏好 */
@media (prefers-reduced-motion: reduce) {
  .term-body .l { animation: none; opacity: 1; }
  .caret { animation: none; }
}
`,
  '',
  '删除动效降级块'
);

fs.writeFileSync(FILE, src, 'utf8');
console.log('\n写入完成，剩余行数：' + src.split('\n').length);
