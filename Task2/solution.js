// Task 2: Async Data Fetcher with Retry
// Implements `fetchWithRetry` which attempts to fetch data from a URL
// using `async/await`, retries on failure up to `maxRetries`, waits
// `delayMs` between attempts, and ultimately returns data or throws
// an informative error after all retries fail.
//
// The module includes a `mockFetch` function that randomly succeeds
// or fails so you can run the file directly to see retry behavior.

/**
 * Sleep for the given milliseconds.
 * @param {number} ms
 * @returns {Promise<void>}
 */
function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/**
 * Mock fetcher that randomly resolves or rejects to simulate network/API behavior.
 * Returns a Promise that resolves to an object { data } or rejects with Error.
 * @param {string} url
 * @param {{successRate?:number, latencyMs?:number}} opts
 * @returns {Promise<{data:any}>}
 */
function mockFetch(url, opts = {}) {
  const { successRate = 0.6, latencyMs = 200 } = opts;
  return new Promise((resolve, reject) => {
    const t = Math.random();
    setTimeout(() => {
      if (t < successRate) {
        resolve({ data: `mock response from ${url}` });
      } else {
        reject(new Error(`mock fetch failed for ${url}`));
      }
    }, latencyMs);
  });
}

/**
 * Fetch data with retries.
 * @param {string} url - Resource URL (used with provided fetcher)
 * @param {{maxRetries?:number, delayMs?:number, fetcher?:function}} options
 * @returns {Promise<any>} - resolves with data on success
 * @throws {Error} - if all retries fail
 */
async function fetchWithRetry(url, options = {}) {
  const { maxRetries = 3, delayMs = 1000, fetcher = mockFetch } = options;

  let attempt = 0;
  let lastError = null;

  // Loop until we either succeed or exhaust attempts.
  for (attempt = 1; attempt <= maxRetries; attempt++) {
    try {
      // Call the fetcher; allow the fetcher to be a function returning a promise.
      const res = await fetcher(url);
      // If the fetcher returns an object with a `data` property, return it directly;
      // otherwise return the whole response to be flexible with real `fetch`.
      if (res && Object.prototype.hasOwnProperty.call(res, "data")) {
        return res.data;
      }
      return res;
    } catch (err) {
      lastError = err instanceof Error ? err : new Error(String(err));
      // If we're not on the last attempt, wait `delayMs` before retrying.
      if (attempt < maxRetries) {
        // eslint-disable-next-line no-console
        console.warn(
          `attempt ${attempt} failed: ${lastError.message}. retrying in ${delayMs}ms...`
        );
        await sleep(delayMs);
        continue;
      }
      // exhausted retries, break and throw below
    }
  }

  // After loop, all attempts failed — throw a descriptive error.
  const message = `fetchWithRetry: all ${maxRetries} attempt(s) failed for ${url}. last error: ${
    lastError && lastError.message
  }`;
  const finalErr = new Error(message);
  finalErr.cause = lastError; // attach cause when supported
  throw finalErr;
}

// If run directly, demonstrate the function with the mock fetcher.
if (require.main === module) {
  (async () => {
    const url = "https://api.example.com/resource";
    try {
      const data = await fetchWithRetry(url, {
        maxRetries: 5,
        delayMs: 1000,
        fetcher: (u) => mockFetch(u, { successRate: 0.35, latencyMs: 150 }),
      });
      // eslint-disable-next-line no-console
      console.log(JSON.stringify({ success: true, url, data }, null, 2));
    } catch (err) {
      // eslint-disable-next-line no-console
      console.error(
        JSON.stringify(
          { success: false, url, error: (err && err.message) || String(err) },
          null,
          2
        )
      );
      process.exitCode = 1;
    }
  })();
}

// Export for use in tests or other modules.
module.exports = { fetchWithRetry, mockFetch, sleep };
