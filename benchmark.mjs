import {Queue} from './docs/queue.js'
import assert from 'node:assert/strict'
console.log(process.version)
for(let run=0;run<6;run++){
 const start=performance.now()
 const q=new Queue(16,3)
 q.enqueue(100000)
 while(q.backlog+q.waiting)q.step(t=>t.id%5===0&&t.attempts===1)
 const elapsed=performance.now()-start
 assert.equal(q.delivered,100000)
 assert.equal(q.retries,20000)
 if(run) console.log(q.tick+' ticks, '+q.delivered+' delivered, '+q.retries+' retries, '+elapsed.toFixed(2)+' ms')
}
