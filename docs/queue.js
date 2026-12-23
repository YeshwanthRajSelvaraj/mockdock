export class Queue {
    workers;
    maxAttempts;
    tick = 0;
    submitted = 0;
    delivered = 0;
    retries = 0;
    dead = [];
    ready = [];
    head = 0;
    scheduled = new Map();
    waiting = 0;
    constructor(workers, maxAttempts) {
        this.workers = workers;
        this.maxAttempts = maxAttempts;
        if (!Number.isInteger(workers) || workers < 1 || workers > 100 ||
            !Number.isInteger(maxAttempts) || maxAttempts < 1 || maxAttempts > 10)
            throw new Error('Use 1–100 workers and 1–10 attempts');
    }
    get backlog() { return this.ready.length - this.head; }
    enqueue(count) {
        if (!Number.isSafeInteger(count) || count < 0 || count > 1000000)
            throw new Error('Invalid message count');
        for (let i = 0; i < count; i++)
            this.ready.push({ id: ++this.submitted, attempts: 0 });
    }
    step(fails) {
        this.tick++;
        const due = this.scheduled.get(this.tick) ?? [];
        for (const task of due)
            this.ready.push(task);
        this.waiting -= due.length;
        this.scheduled.delete(this.tick);
        const events = [];
        while (events.length < this.workers && this.backlog) {
            const task = this.ready[this.head++];
            task.attempts++;
            if (!fails(task)) {
                this.delivered++;
                events.push({ task: { ...task }, status: 'delivered' });
            }
            else if (task.attempts >= this.maxAttempts) {
                this.dead.push(task);
                events.push({ task: { ...task }, status: 'dead' });
            }
            else {
                const target = this.tick + 2 ** (task.attempts - 1);
                const bucket = this.scheduled.get(target) ?? [];
                bucket.push(task);
                this.scheduled.set(target, bucket);
                this.waiting++;
                this.retries++;
                events.push({ task: { ...task }, status: 'retry', due: target });
            }
        }
        if (this.head > 4096 && this.head * 2 >= this.ready.length) {
            this.ready = this.ready.slice(this.head);
            this.head = 0;
        }
        return events;
    }
}
