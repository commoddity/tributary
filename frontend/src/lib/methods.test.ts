import { describe, expect, it } from 'vitest'

import { continueReportConfig, continueReportConfigMethods } from './continue-modal-config'
import { METHOD_HUES, METHOD_ORDER, methodShowsPlan } from './method-label'
import { SHIPPED_METHODS, shippedMethod } from './methods'
import { reportView } from './report-view'

describe('shipped methods', () => {
  it('lists every shipped method once, in reading order', () => {
    expect(SHIPPED_METHODS.map((method) => method.name)).toEqual(METHOD_ORDER)
    expect(new Set(METHOD_ORDER).size).toBe(METHOD_ORDER.length)
  })

  it('registers hue, plan, report view and continue copy for every shipped method', () => {
    for (const method of METHOD_ORDER) {
      const row = shippedMethod(method)
      expect(row, method).toBeDefined()
      expect(METHOD_HUES[method]).toBe(row!.hue)
      expect(methodShowsPlan(method)).toBe(row!.showsPlan)
      expect(reportView({ method })).toBe(row!.reportView)
      expect(continueReportConfigMethods()).toContain(method)
      expect(continueReportConfig(method).disagreementsHeading).not.toBe('')
      expect(continueReportConfig(method).openQuestionsHeading).not.toBe('')
    }
    expect([...continueReportConfigMethods()].sort()).toEqual([...METHOD_ORDER].sort())
  })

  it('gives each shipped method its own hue', () => {
    expect(new Set(SHIPPED_METHODS.map((method) => method.hue)).size).toBe(SHIPPED_METHODS.length)
  })
})
