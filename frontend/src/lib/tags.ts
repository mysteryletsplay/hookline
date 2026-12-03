import { tagsApi, type Tag } from './api'
import { useLoad } from './useLoad'

/** The tags the organization already uses, for suggestions and filters. */
export function useTags() {
  const { data, reload } = useLoad(tagsApi.list, [] as Tag[])
  return { tags: data, reload }
}

/** Keeps the items that carry at least one of the selected tags; all of them when none is selected. */
export function filterByTags<T extends { tags?: string[] }>(items: T[], selected: string[]): T[] {
  if (selected.length === 0) return items
  const wanted = new Set(selected.map((s) => s.toLowerCase()))
  return items.filter((item) => (item.tags ?? []).some((t) => wanted.has(t.toLowerCase())))
}
