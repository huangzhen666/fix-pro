import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const directory = path.dirname(fileURLToPath(import.meta.url))
const root = path.resolve(directory, '../..')
const read = file => JSON.parse(fs.readFileSync(path.join(directory, file), 'utf8'))
const catalog = read('cases.json')
const fixtures = read('fixtures.json')
const routeInventory = read('routes.json')
const coverage = read('coverage.json')
const schema = read('cases.schema.json')
const errors = []
const check = (condition, message) => { if (!condition) errors.push(message) }
const uniqueIds = (items, label) => {
  const ids = items.map(item => item.id)
  check(ids.every(id => typeof id === 'string' && id.length > 0), `${label}: ID must be a nonempty string`)
  check(new Set(ids).size === ids.length, `${label}: duplicate IDs`)
  return new Set(ids)
}
const flowIds = uniqueIds(catalog.flows, 'flows')
const caseIds = uniqueIds(catalog.cases, 'cases')
const fixtureIds = uniqueIds(fixtures.fixtures, 'fixtures')
const routeIds = uniqueIds(routeInventory.routes, 'routes')
const gapIds = uniqueIds(catalog.known_gaps, 'known gaps')
const byFlow = new Map(catalog.flows.map(flow => [flow.id, flow]))
const sourceExists = ref => typeof ref === 'string' && !path.isAbsolute(ref) && !ref.split('/').includes('..') && fs.existsSync(path.join(root, ref))

check(catalog.schema_version === '1.0', 'unsupported catalog version')
check(catalog.cases.length > 0, 'no cases')
for (const item of catalog.cases) {
  for (const key of schema.properties.cases.items.required) check(key in item, `${item.id}: missing ${key}`)
  check(/^TC-F\d{2}-\d{3}$/.test(item.id), `${item.id}: invalid case ID`)
  check(flowIds.has(item.flow_id), `${item.id}: unknown flow ${item.flow_id}`)
  check(item.id.startsWith(`TC-${item.flow_id}-`), `${item.id}: flow ID mismatch`)
  for (const key of ['priority', 'layer', 'environment', 'execution_status', 'automation_status', 'expectation_type']) {
    check(catalog.enums[key].includes(item[key]), `${item.id}: invalid ${key}=${item[key]}`)
  }
  for (const key of ['title', 'cleanup', 'related_test_note']) check(typeof item[key] === 'string' && item[key].trim().length > 0, `${item.id}: empty ${key}`)
  for (const key of ['preconditions', 'steps', 'expected', 'fixture_refs', 'source_refs', 'assertion_scope', 'actors']) {
    check(Array.isArray(item[key]) && item[key].length > 0 && item[key].every(value => typeof value === 'string' && value.trim()), `${item.id}: invalid ${key}`)
  }
  for (const ref of item.fixture_refs) check(fixtureIds.has(ref), `${item.id}: missing fixture ${ref}`)
  for (const ref of [...item.source_refs, ...item.related_test_files]) check(sourceExists(ref), `${item.id}: missing source ${ref}`)
  check(Array.isArray(item.datasets), `${item.id}: datasets must be an array`)
  for (const data of item.datasets) check(data.input && data.expected && typeof data.input === 'object' && typeof data.expected === 'object', `${item.id}: invalid parameter dataset`)
  if (item.known_gap) {
    check(gapIds.has(item.known_gap), `${item.id}: unknown gap ${item.known_gap}`)
    check(item.expectation_type === 'ACCEPTANCE_TARGET', `${item.id}: gap must be an acceptance target`)
  }
  if (item.environment === 'WECHAT_PAY_REAL') check(item.layer === 'PLATFORM', `${item.id}: real payments must have an explicit platform lane`)
}
for (const flow of catalog.flows) {
  check(catalog.cases.some(item => item.flow_id === flow.id), `${flow.id}: no cases`)
  for (const ref of flow.route_refs) check(routeIds.has(ref), `${flow.id}: unknown route ${ref}`)
  for (const ref of flow.fixture_refs) check(fixtureIds.has(ref), `${flow.id}: unknown fixture ${ref}`)
  for (const ref of [...flow.source_refs, ...flow.related_test_files]) check(sourceExists(ref), `${flow.id}: missing source ${ref}`)
}
for (const gap of catalog.known_gaps) {
  for (const ref of gap.source_refs) check(sourceExists(ref), `${gap.id}: missing source ${ref}`)
  const expected = catalog.cases.filter(item => item.known_gap === gap.id).map(item => item.id).sort()
  check(JSON.stringify(expected) === JSON.stringify([...gap.case_refs].sort()), `${gap.id}: case references differ`)
  for (const id of gap.case_refs) check(caseIds.has(id), `${gap.id}: unknown case ${id}`)
}
const routeSource = fs.readFileSync(path.join(root, routeInventory.source), 'utf8')
const registeredRoutes = [...routeSource.matchAll(/mux\.Handle(?:Func)?\("((?:GET|POST|PUT|PATCH|DELETE) [^"]+)"/g)].map(match => match[1]).sort()
const declaredRoutes = routeInventory.routes.map(route => `${route.method} ${route.path}`).sort()
check(new Set(declaredRoutes).size === declaredRoutes.length, 'duplicate route definitions')
check(JSON.stringify(registeredRoutes) === JSON.stringify(declaredRoutes), 'registered routes changed; update routes.json and review flow/test associations')
check(routeInventory.route_count === routeInventory.routes.length, 'route_count mismatch')
for (const route of routeInventory.routes) {
  check(route.flow_ids.length > 0, `${route.id}: no flow association`)
  for (const id of route.flow_ids) {
    check(flowIds.has(id), `${route.id}: unknown flow ${id}`)
    check(byFlow.get(id)?.route_refs.includes(route.id), `${route.id}: flow/route association not bidirectional`)
  }
  check(['PUBLIC', 'PUBLIC_LOGIN', 'ADMIN', 'WORKER', 'CUSTOMER', 'SERVICE_SIGNATURE'].includes(route.access), `${route.id}: invalid access type`)
  if (route.access === 'ADMIN' && !route.path.includes('/auth/')) check(Boolean(route.permission), `${route.id}: missing business permission`)
}
for (const file of coverage.existing_tests) {
  check(sourceExists(file.file), `missing existing test file ${file.file}`)
  if (sourceExists(file.file) && file.file.endsWith('.go')) {
    const content = fs.readFileSync(path.join(root, file.file), 'utf8')
    for (const name of file.test_names) check(content.includes(`func ${name}(`), `renamed existing test ${file.file}#${name}`)
  }
}

const countBy = key => Object.fromEntries([...new Set(catalog.cases.map(item => item[key]))].sort().map(value => [value, catalog.cases.filter(item => item[key] === value).length]))
const counts = {
  case_count: catalog.cases.length,
  flow_count: catalog.flows.length,
  route_count: routeInventory.routes.length,
  by_priority: countBy('priority'),
  by_layer: countBy('layer'),
  by_environment: countBy('environment'),
  by_flow: Object.fromEntries(catalog.flows.map(flow => [flow.id, catalog.cases.filter(item => item.flow_id === flow.id).length])),
}
const normalize = value => value && typeof value === 'object' ? Object.fromEntries(Object.entries(value).sort()) : value
if (!process.argv.includes('--render')) {
  for (const [key, value] of Object.entries(counts)) check(JSON.stringify(normalize(coverage[key])) === JSON.stringify(normalize(value)), `coverage.${key} stale; run --render`)
}
if (errors.length) {
  console.error(errors.join('\n'))
  process.exit(1)
}

if (process.argv.includes('--render')) {
  const lines = [
    '# 当前业务测试用例', '',
    `基线日期 ${catalog.baseline.date}。共 ${catalog.cases.length} 条设计用例，执行状态以 JSON 为准；相关现有测试文件仅作复用参考。完整机器可读字段见 [cases.json](cases.json)，数据准备见 [fixtures.json](fixtures.json)，流程和运行策略见 [说明](README.md)。`, '',
    '每个场景以独立 runId 准备数据。缺口用例采用上线验收目标，当前实现可能不能通过；不能把现有缺陷写成正确行为。', '',
  ]
  for (const flow of catalog.flows) {
    lines.push(`## ${flow.id} ${flow.name}`, '', `参与角色：${flow.actors.join('、')}。`, '', `流程：${flow.summary}`, '')
    for (const item of catalog.cases.filter(item => item.flow_id === flow.id)) {
      lines.push(`### ${item.id} ${item.title}`, '', `优先级 \`${item.priority}\` · 层级 \`${item.layer}\` · 环境 \`${item.environment}\` · 执行 \`${item.execution_status}\``, '', `前置条件：${item.preconditions.join('；')}。`, '', `数据集：${item.fixture_refs.join(', ')}。`, '', '操作步骤：', '')
      item.steps.forEach((step, index) => lines.push(`${index + 1}. ${step}`))
      lines.push('', '预期结果：', '')
      item.expected.forEach(result => lines.push(`- ${result}。`))
      lines.push('')
      if (item.known_gap) lines.push(`阻断关联 \`${item.known_gap}\`，预期类型 \`ACCEPTANCE_TARGET\`；修正缺口后再作为放行用例。`, '')
      if (item.datasets.length) lines.push('参数化数据：', '', '```json', JSON.stringify(item.datasets, null, 2), '```', '')
      lines.push(`清理：${item.cleanup}`, '')
    }
    if (flow.related_test_files.length) lines.push(`现有测试参考：${flow.related_test_files.map(file => `[${path.basename(file)}](../../${file})`).join('、')}。不代表以上全部用例已覆盖。`, '')
  }
  // The canonical JSON is never rewritten by this renderer.
  fs.writeFileSync(path.join(directory, 'cases.md'), lines.join('\n'))
  fs.writeFileSync(path.join(directory, 'coverage.json'), JSON.stringify({ ...coverage, ...counts }, null, 2) + '\n')
  const readmePath = path.join(directory, 'README.md')
  const readme = fs.readFileSync(readmePath, 'utf8')
    .replace(/共有 \*\*\d+ 个流程、\d+ 条测试设计用例、\d+ 个注册接口\*\*/, `共有 **${counts.flow_count} 个流程、${counts.case_count} 条测试设计用例、${counts.route_count} 个注册接口**`)
    .replace(/\d+ 条用例为 P0，\d+ 条为 P1；其中 \d+ 条关联当前缺口/, `${counts.by_priority.P0 ?? 0} 条用例为 P0，${counts.by_priority.P1 ?? 0} 条为 P1；其中 ${catalog.cases.filter(item => item.known_gap).length} 条关联当前缺口`)
  fs.writeFileSync(readmePath, readme)
}
console.log(`Validated ${counts.flow_count} flows, ${counts.case_count} designed cases, ${counts.route_count} routes, ${fixtures.fixtures.length} fixtures and ${catalog.known_gaps.length} known gaps.`)
console.log('Static design validation only; no business scenarios, database operations or real platform transactions were executed.')
