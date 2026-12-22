import { defineStore } from 'pinia'
import { ref } from 'vue'
import { parse } from 'yaml'

import { ReadFile, WriteFile, CopyFile, MoveFile, RemoveFile, Download, HttpGet } from '@/bridge'
import { RulesetHubFilePath, RulesetsFilePath } from '@/constant/app'
import { EmptyRuleSet } from '@/constant/kernel'
import { RulesetFormat } from '@/enums/kernel'
import i18n from '@/lang'
import {
  asyncPool,
  stringifyNoFolding,
  eventBus,
  ignoredError,
  isValidRulesJson,
  migrateRulesets,
  omitArray,
} from '@/utils'

export const useRulesetsStore = defineStore('rulesets', () => {
  const rulesets = ref<App.RuleSet[]>([])
  const rulesetHub = ref<App.RulesetHub>({ geosite: '', geoip: '', list: [] })

  const setupRulesets = async () => {
    const data = await ignoredError(ReadFile, RulesetsFilePath)
    data && (rulesets.value = parse(data))

    await migrateRulesets(rulesets.value, saveRulesets)

    const list = await ignoredError(ReadFile, RulesetHubFilePath)
    list && (rulesetHub.value = JSON.parse(list))
  }

  const saveRulesets = () => {
    const r = omitArray(rulesets.value, ['updating'])
    return WriteFile(RulesetsFilePath, stringifyNoFolding(r))
  }

  const addRuleset = async (r: App.RuleSet) => {
    rulesets.value.push(r)
    try {
      await saveRulesets()
    } catch (error) {
      const idx = rulesets.value.indexOf(r)
      if (idx !== -1) {
        rulesets.value.splice(idx, 1)
      }
      throw error
    }
  }

  const deleteRuleset = async (id: string) => {
    const idx = rulesets.value.findIndex((v) => v.id === id)
    if (idx === -1) return
    const backup = rulesets.value.splice(idx, 1)[0]!
    try {
      await saveRulesets()
    } catch (error) {
      rulesets.value.splice(idx, 0, backup)
      throw error
    }

    eventBus.emit('rulesetChange', { id })
  }

  const editRuleset = async (id: string, r: App.RuleSet) => {
    const idx = rulesets.value.findIndex((v) => v.id === id)
    if (idx === -1) return
    const backup = rulesets.value.splice(idx, 1, r)[0]!
    try {
      await saveRulesets()
    } catch (error) {
      rulesets.value.splice(idx, 1, backup)
      throw error
    }

    eventBus.emit('rulesetChange', { id })
  }

  const _doUpdateRuleset = async (r: App.RuleSet) => {
    if (r.format === RulesetFormat.Source) {
      let body = ''
      let isExist = true

      if (r.type === 'File') {
        body = await ReadFile(r.url)
      } else if (r.type === 'Http') {
        const { body: b } = await HttpGet(r.url)
        body = b
        if (typeof body !== 'string') {
          body = JSON.stringify(body)
        }
      } else if (r.type === 'Manual') {
        body = await ReadFile(r.path).catch(() => '')
        if (!body) {
          body = JSON.stringify(EmptyRuleSet)
          isExist = false
        }
      }

      if (!isValidRulesJson(body)) {
        throw 'Not a valid ruleset data'
      }

      const ruleset = JSON.parse(body)

      r.count = ruleset.rules.reduce(
        (p: number, c: string[]) =>
          Object.values(c).reduce(
            (p, c: string[] | string) => (Array.isArray(c) ? p + c.length : p + 1),
            0,
          ) + p,
        0,
      )

      if (
        (['Http', 'File'].includes(r.type) && r.url !== r.path) ||
        (r.type === 'Manual' && !isExist)
      ) {
        await WriteFile(r.path, JSON.stringify(ruleset, null, 2))
      }
    }

    if (r.format === RulesetFormat.Binary) {
      if ((r.type === 'File' && r.url !== r.path) || r.type === 'Http') {
        const tmpPath = r.path + '.tmp'
        try {
          if (r.type === 'Http') {
            await Download(r.url, tmpPath)
          } else {
            await CopyFile(r.url, tmpPath)
          }
          // .srs files start with "SRS"
          const head = await ReadFile(tmpPath, { Mode: 'Binary', Range: 'bytes=0-2' })
          if (head !== 'U1JT') {
            throw 'Not a valid ruleset data'
          }
          await MoveFile(tmpPath, r.path)
        } finally {
          await ignoredError(RemoveFile, tmpPath)
        }
      }
    }

    r.updateTime = Date.now()
  }

  const updateRuleset = async (id: string) => {
    const r = rulesets.value.find((v) => v.id === id)
    if (!r) throw id + ' Not Found'
    if (r.disabled) throw r.name + ' Disabled'
    try {
      r.updating = true
      await _doUpdateRuleset(r)
      await saveRulesets()
    } finally {
      r.updating = false
    }

    eventBus.emit('rulesetChange', { id })

    return `Ruleset [${r.name}] updated successfully.`
  }

  const updateRulesets = async () => {
    let needSave = false

    const update = async (r: App.RuleSet) => {
      const result = { ok: true, id: r.id, name: r.name, result: '' }
      try {
        r.updating = true
        await _doUpdateRuleset(r)
        needSave = true
        result.result = `Rule-Set [${r.name}] updated successfully.`
      } catch (error: any) {
        result.ok = false
        result.result = `Failed to update rule-set [${r.name}]. Reason: ${error.message || error}`
      } finally {
        r.updating = false
      }
      return result
    }

    const result = await asyncPool(
      5,
      rulesets.value.filter((v) => !v.disabled),
      update,
    )

    if (needSave) await saveRulesets()

    eventBus.emit('rulesetsChange', undefined)

    return result.flatMap((v) => (v.ok && v.value) || [])
  }

  const rulesetHubLoading = ref(false)
  const updateRulesetHub = async () => {
    rulesetHubLoading.value = true
    try {
      const oldHub = rulesetHub.value
      const { body } = await HttpGet<string>(
        'https://github.com/GUI-for-Cores/Ruleset-Hub/releases/download/latest/sing-full.json',
      )
      rulesetHub.value = JSON.parse(body)
      await WriteFile(RulesetHubFilePath, body)

      type HubItem = App.RulesetHub['list'][number]
      const key = (v: HubItem) => `${v.type}:${v.name}`
      const oldMap = new Map(oldHub.list.map((v) => [key(v), v]))
      const newIds = new Set(rulesetHub.value.list.map(key))
      const hasOld = oldHub.list.length !== 0
      const added = hasOld ? rulesetHub.value.list.filter((v) => !oldMap.has(key(v))) : []
      const removed = oldHub.list.filter((v) => !newIds.has(key(v)))
      const updated = rulesetHub.value.list.filter((v) => {
        const old = oldMap.get(key(v))
        return old && (old.count !== v.count || old.description !== v.description)
      })

      const { t } = i18n.global
      const section = <T>(title: string, list: T[], fn: (v: T) => string) =>
        list.length ? [`**${t(title)} (${list.length})**`, '', ...list.map(fn), ''] : []
      const item = (v: HubItem) => `- ${v.name} \`${v.type}\``

      return [
        ...section('rulesets.changes.added', added, item),
        ...section('rulesets.changes.removed', removed, item),
        ...section('rulesets.changes.updated', updated, (v) => {
          const old = oldMap.get(key(v))!
          return old.count !== v.count ? `${item(v)} ${old.count} → ${v.count}` : item(v)
        }),
      ].join('\n')
    } finally {
      rulesetHubLoading.value = false
    }
  }

  const getRulesetById = (id: string) => rulesets.value.find((v) => v.id === id)

  return {
    rulesets,
    setupRulesets,
    saveRulesets,
    addRuleset,
    editRuleset,
    deleteRuleset,
    updateRuleset,
    updateRulesets,
    getRulesetById,

    rulesetHub,
    rulesetHubLoading,
    updateRulesetHub,
  }
})
