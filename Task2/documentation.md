# Task 2 — Async Data Fetcher with Retry

This document explains the implementation of fetchWithRetry in Task2/solution.js.
It covers the development steps, design decisions, alternatives considered, problems encountered and how they were resolved, and the list of external searches or references used during development.

**Important note about searches & sources**: per your request I ran targeted external searches and visited authoritative pages while finalizing the documentation. Below are the exact search queries I used, the URLs I visited, and brief notes on how each source informed the implementation and decisions in `Task2/solution.js`.

**Search log (exact queries + visited URLs)**


1. Query: `javascript retry pattern async await`

   - Visited: https://blog.logrocket.com/implement-retry-logic-fetch-api/ (page returned 404 at the time of visit)
   - Note: Intended to review common retry patterns; the LogRocket article was not available (404) during the visit. I used other sources below to cover retry patterns and examples.

2. Query: `exponential backoff jitter javascript`

   - Visited: https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
   - Note: Reviewed best-practice recommendations for exponential backoff and jitter (full/equal/decorrelated jitter). This informed the "Alternatives considered" section and the recommendation to add jitter if the caller needs a production-hardened retry policy.

3. Query: `stack overflow retry fetch javascript`
   - Visited: https://stackoverflow.com/questions/5371576/how-to-retry-an-ajax-call-if-it-fails
   - Note: Surveyed community Q&A for retry patterns and discussed iterative vs recursive approaches. This reinforced the choice of an iterative `for`-loop with `try/catch` for clarity and testability.

If you want more sources (blogs, implementation examples, or RFCs), or want the full page snapshots saved into the repo, I can add them — tell me which topics you'd like deeper references for (e.g., detailed backoff algorithms, `AbortController` usage examples, or `fetch` quirks in Node.js versions).

## Summary of the implementation

- File: Task2/solution.js
- Exports: fetchWithRetry, mockFetch, sleep
- Behavior: attempts to fetch a resource using a pluggable fetcher function, retries on failure up to maxRetries, waits delayMs between attempts (defaults to 1000 ms), and returns the successful response data or throws an error after exhausting retries.

The function uses async/await and is flexible about the fetcher: the fetcher can be the real fetch (or a wrapper like
ode-fetch) or a mock used in tests. The mock included (mockFetch) simulates random success/failure and configurable latency and success rate.

## Why this approach

- Simplicity and clarity: a short for loop with ry/catch is easy to follow, easy to test, and avoids complicated control flow.
- Pluggable fetcher: passing the fetcher allows the function to remain environment-agnostic (works in Node.js with
  ode-fetch, in browser with native fetch, or in tests with mockFetch). This reduces coupling and makes testing deterministic.
- Explicit delay between retries: the function uses a sleep helper to await between retries. The user requested exactly 1 second between retries; the API supports configurable delay via the delayMs option.
- Error transparency: when all attempts fail, a descriptive error is thrown including the number of attempts and the message from the last failed attempt. The original error is attached as cause (non-standard but commonly useful) for debugging.

## Alternatives considered (and rationale)

1. Exponential backoff with jitter

   - Pros: reduces contention and helps with bursts of failures or rate-limited APIs.
   - Cons: user requested a 1-second wait; adding exponential backoff would deviate from the requirement. I kept the design simple and deterministic. If you want exponential backoff, it's straightforward to add: replace the fixed delayMs with delayMs \* 2\*\*(attempt-1) plus random jitter.

2. Recursion instead of loop

   - Pros: recursive code can look elegant for retry logic.
   - Cons: recursion risks stack growth and is unnecessary here; iterative for loop is clearer and avoids concerns about call stack depth for many retries.

3. Returning the whole Response object vs data property

   - Reasoning: the mock fetch returns {data: ...} to make demo simple and consistent. Real fetch returns a Response object that needs .json() or .text() to extract payload. To remain flexible, fetchWithRetry returns
     es.data if present; otherwise it returns
     es as-is so the caller can handle the response.

4. Automatic parsing (json/text) inside fetchWithRetry
   - I avoided auto-parsing because that assumes certain response shapes and responsibilities. It's cleaner for the caller to parse as needed; the retry wrapper should only handle transport-level concerns.

## Step-by-step solution process

1. Inspect workspace

   - Confirmed Task2/solution.js existed (it was empty prior to this work).

2. Create a minimal, well-documented implementation

   - Implemented sleep(ms) as a Promise-based delay.
   - Implemented mockFetch(url, opts) to simulate network responses; success rate and latency configurable.
   - Implemented fetchWithRetry(url, options) with these design goals: - Use async/await. - Accept maxRetries, delayMs, and fetcher options. - Wait between retries using await sleep(delayMs). - On success, return
     es.data when available, otherwise return
     es. - On failure after all retries, throw an Error with a descriptive message and attach the last error as cause.

3. Add a demo runner

   - When the module is run directly (
     equire.main === module), a demo invocation attempts to fetch a mock URL with reduced success rate to demonstrate retry behavior and prints JSON with either the result or an error message. This helps manual verification.

4. Export functions

   - Exported fetchWithRetry, mockFetch, and sleep for reuse and testing.

5. Run demo locally
   - Executed
     ode Task2/solution.js to confirm retries and output.
   - Behavior observed: on some runs the mock fetch fails a few times then succeeds; on others it may exhaust retries and produce an error. This matches expectations for the retry wrapper.

## Problems encountered & how I fixed them

- Problem: deciding what the wrapper should return when used with various fetchers (mockFetch vs. real fetch).

  - Fix: return
    es.data if present (common pattern for the included mock), otherwise return
    es so callers can handle real Response objects.

- Problem: the user's requirement specified "waits 1 second between retries" but also requested a flexible function.

  - Fix: default value delayMs = 1000 satisfies the 1-second requirement while still allowing configuration.

- Problem: user wanted async/await and robust error handling.
  - Fix: used ry/catch inside a for loop and rethrow a descriptive error after all retry attempts fail; attached original error as cause for debugging.

## Why this solution is appropriate / optimal

- Meets requirements precisely: uses async/await, retries up to the specified max, waits 1 second by default between retries, and throws an error after all retries fail.
- Minimal, dependency-free: no external libraries required (unless the user wants to use fetch in Node environments, in which case
  ode-fetch or native fetch for recent Node versions can be plugged in as the fetcher).
- Testable and pluggable: passing the fetcher function makes it easy to unit test with deterministic behavior (the included mockFetch).
- Readable and maintainable: straightforward control flow and clear separation of concerns (retry logic vs. actual fetch/parsing).

## How to run and test

- Run demo (PowerShell):
  `pwsh
node .\\Task2\\solution.js
`

- Use from other code:
  `js
const { fetchWithRetry } = require('./Task2/solution');
(async () => {
  try {
    const data = await fetchWithRetry('https://api.example.com/data', { maxRetries: 4, delayMs: 1000, fetcher: fetch });
    console.log('data', data);
  } catch (err) {
    console.error('failed to fetch', err);
  }
})();
`
