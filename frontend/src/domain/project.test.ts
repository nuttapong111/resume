import { expect, test } from 'vitest'
import { blankProject, movedIds, nextProject, parseTags, type Section } from './project'

const make = (id: string, section: Section) => ({ ...blankProject(), id, slug: id, section })
const list = [make('a', 'company'), make('b', 'company'), make('c', 'company'), make('x', 'personal')]

test('moves only inside the section', () => {
  expect(movedIds(list, 'a', 1)).toEqual(['b', 'a', 'c'])
  expect(movedIds(list, 'c', -1)).toEqual(['a', 'c', 'b'])
  expect(movedIds(list, 'a', -1)).toBeUndefined()
  expect(movedIds(list, 'c', 1)).toBeUndefined()
})

test('next project stays in the section and goes round', () => {
  expect(nextProject(list, 'a')?.slug).toBe('b')
  expect(nextProject(list, 'c')?.slug).toBe('a')
  expect(nextProject(list, 'x')).toBeUndefined()
})

test('tags are split by comma', () => {
  expect(parseTags(' Go, ,Vue ')).toEqual(['Go', 'Vue'])
})
