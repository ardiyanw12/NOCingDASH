import { readFileSync } from 'node:fs'
import { strict as assert } from 'node:assert'

const app = readFileSync(new URL('../main.tsx', import.meta.url), 'utf8')
assert.match(app, /<main[^>]+aria-labelledby="page-title"/, 'source declares a named main landmark')
assert.match(app, /<h1 id="page-title">NOCingDASH<\/h1>/, 'source declares the page title')
assert.match(app, /<section[^>]+aria-labelledby="welcome-title"/, 'source declares a named section landmark')
assert.match(app, /<h2 id="welcome-title">Network overview<\/h2>/, 'source declares the section heading')
assert.match(app, /aria-hidden="true"/, 'source marks decorative elements hidden')
console.log('PASS: frontend source accessibility contract (static check; no DOM rendering)')
