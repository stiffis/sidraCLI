const fs = require('node:fs')
const native = require('../../build/native/sidra.node')
const operate = require('../operation.cjs')
const fixture = require('./fixture.cjs')
global.window = fixture((op, value) => fs.appendFileSync(process.argv[2], JSON.stringify({op, value}) + '\n'), {longQueue:true})
native.start(async raw => {
  const request = JSON.parse(raw)
  try {
    const value = await operate(request)
    native.reply(JSON.stringify({id: request.id, value}))
  } catch {
    native.reply(JSON.stringify({id: request.id, error: 'failed'}))
  }
}).then(code => { process.exitCode = code })
