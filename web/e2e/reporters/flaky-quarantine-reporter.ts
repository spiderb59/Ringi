import fs from 'node:fs'
import path from 'node:path'
import type { FullResult, Reporter, TestCase, TestResult } from '@playwright/test/reporter'

interface FlakyEntry {
  title: string
  file: string
  attempts: number
  detectedAt: string
}

export default class FlakyQuarantineReporter implements Reporter {
  private flakyTests: FlakyEntry[] = []

  onTestEnd(test: TestCase, result: TestResult): void {
    if (test.outcome() === 'flaky') {
      const entry: FlakyEntry = {
        title: test.titlePath().join(' > '),
        file: test.location.file,
        attempts: result.retry + 1,
        detectedAt: new Date().toISOString(),
      }
      this.flakyTests.push(entry)
      console.warn(
        `[FLAKY QUARANTINE] Test passed only on retry (${entry.attempts} attempts): ${entry.title}`,
      )
    }
  }

  onEnd(_result: FullResult): void {
    if (this.flakyTests.length === 0) {
      return
    }
    const outPath = path.resolve(process.cwd(), 'e2e/.flaky-detected.json')
    fs.writeFileSync(outPath, JSON.stringify(this.flakyTests, null, 2), 'utf-8')
  }
}
