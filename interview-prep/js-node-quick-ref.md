# JavaScript + Node.js Quick Ref (for CloudSEK interview)

**Read time:** ~12 min. Covers: Event Loop, Callbacks, Promises, async/await, Closures, `this`.

---

## 1. Event Loop

Node.js runs a **single-threaded event loop**. Phases execute in order:

```
   ┌───────────────────────────┐
┌─>│           timers          │  ← setTimeout, setInterval
│  └─────────────┬─────────────┘
│  ┌─────────────┴─────────────┐
│  │     pending callbacks     │  ← I/O callbacks deferred to next iteration
│  └─────────────┬─────────────┘
│  ┌─────────────┴─────────────┐
│  │       idle, prepare       │  ← internal only
│  └─────────────┬─────────────┘
│  ┌─────────────┴─────────────┐
│  │           poll            │  ← retrieve new I/O events (most code runs here)
│  └─────────────┬─────────────┘
│  ┌─────────────┴─────────────┐
│  │           check           │  ← setImmediate
│  └─────────────┬─────────────┘
│  ┌─────────────┴─────────────┐
│  │      close callbacks      │  ← socket.on('close')
│  └───────────────────────────┘
```

### Microtasks vs Macrotasks

**Microtasks** drain BEFORE the next macrotask:
- `process.nextTick()` — runs before each phase (highest priority)
- Promise `.then()` / `.catch()` — microtask queue
- `queueMicrotask()`

**Macrotasks** run in their respective phase:
- `setTimeout` / `setInterval` → timers phase
- `setImmediate` → check phase
- I/O callbacks → poll phase

### ✅ Interview Question

**Q:** *"What is the output of this code?"*
```javascript
console.log('1');
setTimeout(() => console.log('2'), 0);
Promise.resolve().then(() => console.log('3'));
process.nextTick(() => console.log('4'));
setImmediate(() => console.log('5'));
console.log('6');
```

**A:**
```
1   // synchronous
6   // synchronous
4   // nextTick runs before check phase
3   // Promise microtask (after nextTick)
2   // setTimeout in timers phase
5   // setImmediate in check phase
```

Why `4` before `3`? `process.nextTick` has higher priority than Promise microtasks in Node.js.

**Q:** *"setTimeout(fn, 0) vs setImmediate(fn) — what's the difference?"*

**A:** `setTimeout(fn, 0)` runs in the **timers** phase. `setImmediate(fn)` runs in the **check** phase. Inside an I/O cycle (e.g., inside `fs.readFile` callback), `setImmediate` always fires before `setTimeout`. In the main module, order is non-deterministic (depends on process performance).

---

## 2. Callback Functions

A callback is a function passed as an argument to another function, executed later.

```javascript
function fetchData(callback) {
  setTimeout(() => {
    callback(null, "data received");
  }, 1000);
}

fetchData((err, data) => {
  if (err) console.error(err);
  console.log(data); // "data received"
});
```

### Error-First Callback Pattern (Node.js convention)

```javascript
fs.readFile('/path/file.txt', (err, data) => {
  if (err) {
    console.error('Error:', err);
    return;
  }
  console.log('Data:', data.toString());
});
```

First arg is always `err` (null if success), second is the result.

### ✅ Interview Question

**Q:** *"What's callback hell and how do you avoid it?"*

**A:** Nested callbacks that create a pyramid shape, making code hard to read and error-prone. Solutions: Promises, async/await, or modularizing callbacks into named functions.

```javascript
// Callback hell
getUser(id, (err, user) => {
  getPosts(user.id, (err, posts) => {
    getComments(posts[0].id, (err, comments) => {
      console.log(comments);
    });
  });
});

// With async/await
async function getCommentsForUser(id) {
  const user = await getUser(id);
  const posts = await getPosts(user.id);
  return await getComments(posts[0].id);
}
```

---

## 3. Promises

A Promise represents a value that may be available now, later, or never.

**States:** `pending` → `fulfilled` | `rejected`

```javascript
const promise = new Promise((resolve, reject) => {
  setTimeout(() => {
    resolve('done');
    // or: reject(new Error('failed'));
  }, 1000);
});

promise
  .then(result => console.log(result))
  .catch(error => console.error(error))
  .finally(() => console.log('cleanup'));
```

### Static Methods

| Method | Behavior |
|--------|----------|
| `Promise.all([...])` | Waits for ALL to resolve. **Rejects fast** — fails on first rejection |
| `Promise.allSettled([...])` | Waits for ALL to complete (resolve OR reject). Returns results for each |
| `Promise.race([...])` | Resolves/rejects with **first** settled promise |
| `Promise.any([...])` | Resolves with **first fulfilled**. Rejects only if ALL reject |

### ✅ Interview Question

**Q:** *"What's the difference between Promise.all and Promise.allSettled?"*

**A:** `Promise.all` short-circuits — if any promise rejects, it rejects immediately with that error. `Promise.allSettled` waits for every promise to settle (resolve or reject) and returns an array of `{status, value}` or `{status, reason}` objects. Use `allSettled` when you need all results even if some fail.

**Q:** *"Write a function that fetches N URLs concurrently"*

```javascript
async function fetchAll(urls) {
  const results = await Promise.all(
    urls.map(url =>
      fetch(url)
        .then(res => res.json())
        .catch(err => ({ error: err.message }))
    )
  );
  return results;
}
```

---

## 4. Async/Await

Syntactic sugar over Promises. An `async` function always returns a Promise. `await` pauses execution within that function until the Promise settles.

```javascript
async function getData() {
  try {
    const result = await fetch('/api/data');
    const json = await result.json();
    return json;
  } catch (error) {
    console.error('Failed:', error);
    throw error;
  }
}
```

### ✅ Interview Question

**Q:** *"How does error handling differ between Promises and async/await?"*

**A:** Promises use `.catch()` chaining. async/await uses `try/catch` blocks. With async/await, unhandled errors in the try block jump to catch automatically. Both handle the same errors — it's a syntax preference.

```javascript
// Promise style
fetch('/data')
  .then(handleResponse)
  .catch(handleError);

// async/await style
try {
  const data = await fetch('/data');
  await handleResponse(data);
} catch (err) {
  handleError(err);
}
```

**Q:** *"Can you use await outside an async function?"*

**A:** Not in CommonJS modules (Node default). In ESM modules (Node 14+ with `"type": "module"` in package.json) you can use top-level await.

---

## 5. Closures

A closure is a function that retains access to its **lexical scope** even when executed outside that scope.

```javascript
function outer(x) {
  return function inner(y) {
    return x + y;  // inner remembers x from outer's scope
  };
}

const add5 = outer(5);
console.log(add5(3)); // 8
```

### Common Use Cases

**Module pattern (IIFE):**
```javascript
const counter = (function() {
  let count = 0;  // private variable
  return {
    increment: () => ++count,
    decrement: () => --count,
    getCount: () => count
  };
})();
```

**Callback with preserved state:**
```javascript
for (var i = 0; i < 3; i++) {
  setTimeout(() => console.log(i), 100); // 3, 3, 3 (all reference same i)
}

for (let i = 0; i < 3; i++) {
  setTimeout(() => console.log(i), 100); // 0, 1, 2 (let creates new binding)
}

// Classic fix with closure
for (var i = 0; i < 3; i++) {
  ((j) => setTimeout(() => console.log(j), 100))(i); // 0, 1, 2
}
```

### ✅ Interview Question

**Q:** *"What's a closure and give an example of where you'd use it?"*

**A:** A closure is a function that remembers its lexical scope. Use cases: data privacy (module pattern), function factories (currying), maintaining state in callbacks (event handlers), and memoization.

---

## 6. The `this` Keyword

`this` is determined by **how a function is called** (not where it's defined).

| Call pattern | `this` value |
|-------------|-------------|
| Regular function `fn()` | global (`window` in browser, `global` in Node, or `undefined` in strict mode) |
| Method call `obj.fn()` | the object before the dot |
| Arrow function `() => {}` | lexical scope (inherits from enclosing context) |
| `.call(thisArg)` / `.apply(thisArg)` / `.bind(thisArg)` | the explicitly passed `thisArg` |
| `new Fn()` | the new instance being created |

```javascript
const obj = {
  name: 'test',
  regular: function() { return this.name; },
  arrow: () => this.name
};

console.log(obj.regular()); // 'test'
console.log(obj.arrow());    // undefined (arrow inherits outer scope, not obj)
```

### ✅ Interview Question

**Q:** *"What's the difference between an arrow function and a regular function?"*

**A:** Three differences:
1. **`this` binding** — arrow inherits `this` from enclosing scope (lexical). Regular function gets `this` from caller.
2. **Cannot be used as constructor** — arrow functions can't be called with `new` (no `prototype` property).
3. **No `arguments` object** — arrows don't have their own `arguments`; use rest params `...args` instead.

```javascript
const obj = {
  items: [1, 2, 3],
  print: function() {
    // Need arrow here to capture `this` lexically
    this.items.forEach(item => console.log(this.name, item));
  }
};
```

**Q:** *"What does .bind() do?"*

**A:** Creates a new function with `this` permanently bound to the specified value. Unlike `.call()` and `.apply()`, it doesn't invoke the function immediately — it returns a new function.

```javascript
const module = {
  x: 42,
  getX: function() { return this.x; }
};

const unbound = module.getX;
console.log(unbound()); // undefined (this is global)

const bound = module.getX.bind(module);
console.log(bound()); // 42
```

---

## Interview Question Summary Table

| Topic | Question | Key point |
|-------|----------|-----------|
| Event Loop | "Output of nextTick/Promise/setTimeout/setImmediate?" | nextTick → Promise microtask → setTimeout → setImmediate |
| Event Loop | "setTimeout(fn,0) vs setImmediate?" | Inside I/O: setImmediate wins. Outside: non-deterministic |
| Callbacks | "What's callback hell?" | Pyramid of doom → solved by Promises/async-await |
| Callbacks | "Error-first callback pattern?" | `function(err, result)` — first arg is always error |
| Promises | "Promise.all vs allSettled?" | all rejects fast; allSettled waits for everyone |
| Promises | "Fetch N URLs concurrently" | `Promise.all(urls.map(fetch))` with error handling |
| async/await | "Error handling differences?" | Promises → .catch(); async/await → try/catch |
| async/await | "Can you await outside async?" | No in CommonJS; yes in ESM with top-level await |
| Closures | "What is a closure?" | Function + lexical scope. Module pattern, callbacks, currying |
| Closures | "Fix this: for(var i... setTimeout)" | Use `let` or IIFE closure to capture each iteration |
| `this` | "Arrow vs regular function?" | Arrow = lexical this. Regular = caller. Arrow: no new, no arguments |
| `this` | "What does .bind() do?" | Creates new function with permanent `this`. Doesn't invoke |

---

## Go → Node Translation Table (For the interviewer)

| Go | Node.js |
|----|---------|
| `go func()` | `Promise.resolve().then(() => fn())` |
| `chan` | `EventEmitter` + `Stream` |
| `sync.WaitGroup` | `Promise.all()` |
| `errgroup.Group` | `Promise.allSettled()` + error aggregation |
| `select { case <-ch: }` | `Promise.race()` |
| `context.Context` | `AbortController` / `AbortSignal` |
| `io.Reader` / `io.Writer` | `Readable` / `Writable` Stream |
| `defer` | `try { ... } finally { ... }` |
| `interface{}` | TypeScript `any` / dynamic typing |
| `struct` with methods | Class or object literal |

---

## Go-to framing for the interview

> "I primarily build in Go, which uses goroutines and channels for concurrency. Node.js achieves the same via its event loop and async/await. The patterns translate directly — a buffered channel in Go is equivalent to an EventEmitter with backpressure, errgroup fan-out maps to Promise.allSettled, and select over channels maps to Promise.race. I'm comfortable picking up Node.js quickly because the concurrency model is conceptually familiar."
