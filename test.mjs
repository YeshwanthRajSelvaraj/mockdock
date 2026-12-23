import test from 'node:test'
import assert from 'node:assert/strict'
import {Queue} from './docs/queue.js'

test('FIFO and capacity',()=>{
 const q=new Queue(2,3); q.enqueue(3)
 assert.deepEqual(q.step(()=>false).map(e=>e.task.id),[1,2])
 assert.equal(q.backlog,1)
})
test('exponential delays and dead lettering',()=>{
 const q=new Queue(1,3); q.enqueue(1)
 assert.equal(q.step(()=>true)[0].due,2)
 assert.equal(q.step(()=>true)[0].due,4)
 assert.deepEqual(q.step(()=>true),[])
 assert.equal(q.step(()=>true)[0].status,'dead')
 assert.equal(q.dead.length,1)
})
test('recovery and conservation under load',()=>{
 const q=new Queue(7,4);q.enqueue(20000)
 for(let i=0;i<6000;i++){
  q.step(t=>t.attempts===1)
  assert.equal(q.backlog+q.waiting+q.delivered+q.dead.length,q.submitted)
 }
 assert.equal(q.delivered,20000)
})
test('reject invalid inputs',()=>{assert.throws(()=>new Queue(0,3));assert.throws(()=>new Queue(1,1).enqueue(-1))})
