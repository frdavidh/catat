import assert from 'node:assert/strict'
import { test } from 'node:test'
import { amountToInput, fillTrend, parseAmount, periodRange, toDateInput, toTimestamp } from '../src/lib/format.js'

test('parseAmount membaca format Indonesia', () => {
  assert.equal(parseAmount('50000'), '50000')
  assert.equal(parseAmount('50.000'), '50000')
  assert.equal(parseAmount('Rp 1.250.000,50'), '1250000.50')
  assert.equal(parseAmount('12,5'), '12.5')
})

test('parseAmount menolak isian yang ambigu atau tidak valid', () => {
  for (const input of ['', '0', '-5', 'abc', '12.5', '1.00.000', '1,2,3', '1e5', '1,23456', '1'.repeat(16)]) {
    assert.equal(parseAmount(input), null, input)
  }
})

test('amountToInput bisa dibaca kembali', () => {
  for (const value of [1, 50000, 1250000.5, 0.25]) {
    assert.equal(Number(parseAmount(amountToInput(value))), value)
  }
})

test('toTimestamp: hari ini memakai jam sekarang, tanggal lain tengah hari', () => {
  const now = new Date(2027, 0, 15, 8, 30)
  assert.equal(toTimestamp('2027-01-15', now), now.toISOString())
  assert.equal(toTimestamp('2027-01-10', now), new Date(2027, 0, 10, 12).toISOString())
})

test('periodRange', () => {
  const now = new Date(2027, 0, 15, 8, 30)
  const days = periodRange('30d', now)
  assert.equal(toDateInput(days.start), '2026-12-17')
  assert.equal(toDateInput(days.end), '2027-01-15')

  assert.equal(toDateInput(periodRange('month', now).start), '2027-01-01')

  const previous = periodRange('last-month', now)
  assert.equal(toDateInput(previous.start), '2026-12-01')
  assert.equal(toDateInput(previous.end), '2026-12-31')
})

test('fillTrend mengisi hari kosong dan mempertahankan tanggal di luar rentang', () => {
  const range = { start: new Date(2027, 0, 2), end: new Date(2027, 0, 4, 23, 59) }
  const days = fillTrend(
    [
      { date: '2027-01-01', total_amount: 5 },
      { date: '2027-01-03', total_amount: 7 },
    ],
    range,
  )
  assert.deepEqual(days, [
    { date: '2027-01-01', total: 5 },
    { date: '2027-01-02', total: 0 },
    { date: '2027-01-03', total: 7 },
    { date: '2027-01-04', total: 0 },
  ])
})
