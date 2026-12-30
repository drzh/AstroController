import {readFileSync} from 'node:fs'
import {summarize,recommend} from '../web/jog/calibration.mjs'
const rows=process.argv.slice(2).map(file=>summarize(JSON.parse(readFileSync(file,'utf8'))))
console.table(rows)
console.log('Candidate for further supervised testing only',recommend(rows)??'—')
