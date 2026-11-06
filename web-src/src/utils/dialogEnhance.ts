// 全局对话框增强工具：
// 让所有弹出对话框（useDialog 产生的 n-dialog、n-modal 卡片）支持：
//   1) 按住标题栏拖动移动对话框；
//   2) 鼠标移到对话框边缘/四角时调整大小。
// 原理：naive-ui 的对话框是动态插入 body 的，这里用 MutationObserver 监听
// 新增的对话框节点并自动注入拖动与缩放能力，无需在每个调用点逐个改造。

const EDGE = 6 // 边缘热区宽度（px）
const CORNER = 10 // 四角热区尺寸（px），稍大方便抓取
const MIN_W = 320 // 调整大小时的最小宽度
const MIN_H = 200 // 调整大小时的最小高度
const FLAG = 'data-dlg-enhanced' // 防重复注入标记

type Dir = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'

const DIRS: Dir[] = ['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw']

// 各方向对应的缩放光标
const CURSORS: Record<Dir, string> = {
  n: 'ns-resize',
  s: 'ns-resize',
  e: 'ew-resize',
  w: 'ew-resize',
  ne: 'nesw-resize',
  sw: 'nesw-resize',
  nw: 'nwse-resize',
  se: 'nwse-resize'
}

// 对话框头部（拖动手柄）与内容区的类名：n-dialog 用 __title，n-modal 卡片用 n-card-header / n-card-content
const HEADER_SEL = '.n-dialog__title, .n-card-header'
const CONTENT_SEL = '.n-dialog__content, .n-card-content'
const ACTION_SEL = '.n-dialog__action, .n-card__action'

// 拖动/缩放开始前把对话框从 flex 居中流中“钉”出来：
// 转为 fixed 定位并锁定当前位置，此后移动/缩放直接改 left/top/width/height。
// 用 offset*（布局坐标，不受入场缩放动画影响）计算，避免动画期间交互钉错位置。
function pin(el: HTMLElement): void {
  let left = 0
  let top = 0
  let node: HTMLElement | null = el
  while (node) {
    left += node.offsetLeft
    top += node.offsetTop
    node = node.offsetParent as HTMLElement | null
  }
  el.style.position = 'fixed'
  el.style.left = `${left}px`
  el.style.top = `${top}px`
  el.style.right = 'auto'
  el.style.bottom = 'auto'
  el.style.width = `${el.offsetWidth}px`
  el.style.margin = '0'
  el.style.boxSizing = 'border-box'
  // 清除入场缩放动画残留的 transform，避免动画未结束时交互导致视觉尺寸与布局尺寸不一致
  el.style.transform = 'none'
  // 纵向 flex：头部/底部固定，内容区可滚动，缩小对话框时内容不外溢
  el.style.display = 'flex'
  el.style.flexDirection = 'column'
  el.style.overflow = 'hidden'
  el.style.maxHeight = 'calc(100vh - 24px)'
  const content = el.querySelector<HTMLElement>(CONTENT_SEL)
  if (content) {
    content.style.flex = '1 1 auto'
    content.style.minHeight = '0'
    content.style.overflow = 'auto'
  }
  const header = el.querySelector<HTMLElement>(HEADER_SEL)
  if (header) header.style.flexShrink = '0'
  const action = el.querySelector<HTMLElement>(ACTION_SEL)
  if (action) action.style.flexShrink = '0'
}

// 按住标题栏拖动移动
function setupDrag(el: HTMLElement, handle: HTMLElement): void {
  handle.style.cursor = 'move'
  // n-dialog 的标题行默认不是通栏，撑满头部整行以便整行都可拖动
  if (handle.classList.contains('n-dialog__title')) {
    handle.style.display = 'flex'
    handle.style.alignItems = 'center'
    handle.style.width = '100%'
  }
  handle.addEventListener('mousedown', (e: MouseEvent) => {
    if (e.button !== 0) return
    // 点在头部内的关闭按钮等控件上时不进入拖动
    if ((e.target as HTMLElement).closest('.n-base-close, .n-dialog__close, .n-card-header__close, button')) return
    e.preventDefault()
    pin(el)
    document.body.style.userSelect = 'none'
    const rect = el.getBoundingClientRect()
    const width = el.offsetWidth
    const offsetX = e.clientX - rect.left
    const offsetY = e.clientY - rect.top
    const onMove = (ev: MouseEvent) => {
      // 限制在视口内：标题栏始终可见、对话框至少留 80px 可抓取
      const left = Math.min(Math.max(ev.clientX - offsetX, 80 - width), window.innerWidth - 80)
      const top = Math.min(Math.max(ev.clientY - offsetY, 0), window.innerHeight - 40)
      el.style.left = `${left}px`
      el.style.top = `${top}px`
    }
    const onUp = () => {
      document.removeEventListener('mousemove', onMove)
      document.body.style.userSelect = ''
    }
    document.addEventListener('mousemove', onMove)
    document.addEventListener('mouseup', onUp, { once: true })
  })
}

// 边缘/四角调整大小
function setupResize(el: HTMLElement, dir: Dir, handle: HTMLElement): void {
  handle.addEventListener('mousedown', (e: MouseEvent) => {
    if (e.button !== 0) return
    e.preventDefault()
    e.stopPropagation()
    pin(el)
    document.body.style.userSelect = 'none'
    // 起点用布局尺寸（offset*）：pin 后元素为 fixed，offsetLeft/Top 即视口坐标
    const start = { x: e.clientX, y: e.clientY, left: el.offsetLeft, top: el.offsetTop, w: el.offsetWidth, h: el.offsetHeight }
    const onMove = (ev: MouseEvent) => {
      const dx = ev.clientX - start.x
      const dy = ev.clientY - start.y
      let { left, top, w, h } = start
      // 含 e/s 方向只改宽高；含 w/n 方向同时反向改 left/top
      if (dir.includes('e')) w = Math.max(MIN_W, start.w + dx)
      if (dir.includes('s')) h = Math.max(MIN_H, start.h + dy)
      if (dir.includes('w')) {
        w = Math.max(MIN_W, start.w - dx)
        left = start.left + start.w - w
      }
      if (dir.includes('n')) {
        h = Math.max(MIN_H, start.h - dy)
        top = start.top + start.h - h
      }
      el.style.width = `${w}px`
      el.style.height = `${h}px`
      el.style.left = `${left}px`
      el.style.top = `${top}px`
    }
    const onUp = () => {
      document.removeEventListener('mousemove', onMove)
      document.body.style.userSelect = ''
    }
    document.addEventListener('mousemove', onMove)
    document.addEventListener('mouseup', onUp, { once: true })
  })
}

// 在对话框边缘内侧创建透明缩放热区
function createHandle(el: HTMLElement, dir: Dir): HTMLElement {
  const h = document.createElement('div')
  h.style.position = 'absolute'
  h.style.zIndex = '100'
  h.style.cursor = CURSORS[dir]
  switch (dir) {
    case 'n':
      Object.assign(h.style, { top: '0', left: `${CORNER}px`, right: `${CORNER}px`, height: `${EDGE}px` })
      break
    case 's':
      Object.assign(h.style, { bottom: '0', left: `${CORNER}px`, right: `${CORNER}px`, height: `${EDGE}px` })
      break
    case 'e':
      Object.assign(h.style, { right: '0', top: `${CORNER}px`, bottom: `${CORNER}px`, width: `${EDGE}px` })
      break
    case 'w':
      Object.assign(h.style, { left: '0', top: `${CORNER}px`, bottom: `${CORNER}px`, width: `${EDGE}px` })
      break
    case 'ne':
      Object.assign(h.style, { top: '0', right: '0', width: `${CORNER}px`, height: `${CORNER}px` })
      break
    case 'nw':
      Object.assign(h.style, { top: '0', left: '0', width: `${CORNER}px`, height: `${CORNER}px` })
      break
    case 'se':
      Object.assign(h.style, { bottom: '0', right: '0', width: `${CORNER}px`, height: `${CORNER}px` })
      break
    case 'sw':
      Object.assign(h.style, { bottom: '0', left: '0', width: `${CORNER}px`, height: `${CORNER}px` })
      break
  }
  el.appendChild(h)
  return h
}

// 给单个对话框注入能力：先转 relative（热区定位锚点），再挂拖动与 8 向缩放
function enhance(el: HTMLElement): void {
  if (el.getAttribute(FLAG)) return
  el.setAttribute(FLAG, 'y')
  if (getComputedStyle(el).position === 'static') {
    el.style.position = 'relative'
  }
  const header = el.querySelector<HTMLElement>(HEADER_SEL)
  if (header) setupDrag(el, header)
  for (const dir of DIRS) {
    setupResize(el, dir, createHandle(el, dir))
  }
}

// 启动全局监听：扫描已有节点 + 监听后续动态插入的对话框
let started = false

export function setupDialogEnhance(): void {
  if (started) return
  started = true

  document.querySelectorAll<HTMLElement>('.n-dialog, .n-modal').forEach(enhance)

  const observer = new MutationObserver((muts) => {
    for (const m of muts) {
      for (const node of m.addedNodes) {
        if (!(node instanceof HTMLElement)) continue
        if (node.matches('.n-dialog, .n-modal')) {
          enhance(node)
        } else {
          node.querySelectorAll<HTMLElement>('.n-dialog, .n-modal').forEach(enhance)
        }
      }
    }
  })
  observer.observe(document.body, { childList: true, subtree: true })
}
