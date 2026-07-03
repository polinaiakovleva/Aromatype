import { PerfumeCard } from 'aromatype'
import type { Perfume } from 'aromatype'

const chanel: Perfume = {
  id: 1,
  name: 'No. 5',
  brand: 'Chanel',
  image_url: '',
  description: 'Легендарный аромат, созданный в 1921 году. Роскошный цветочно-альдегидный букет с жасмином, розой и сандаловым деревом.',
  gender: 'женский',
  price: 18900,
  accords: ['цветочный', 'альдегидный'],
  notes_top: ['альдегиды', 'иланг-иланг'],
  notes_middle: ['жасмин', 'роза'],
  notes_base: ['сандал', 'ваниль'],
}

const tomFord: Perfume = {
  id: 2,
  name: 'Tobacco Vanille',
  brand: 'Tom Ford',
  image_url: 'https://picsum.photos/seed/tobacco-vanille/400/400',
  description: 'Тёплый гурманский аромат с табаком, ванилью и специями.',
  gender: 'унисекс',
  price: 24500,
  accords: ['гурманский', 'пряный'],
  notes_top: ['табак', 'корица'],
  notes_middle: ['ваниль', 'какао'],
  notes_base: ['дубовый мох', 'мускус'],
}

export function Default() {
  return <PerfumeCard perfume={chanel} />
}

export function WithImage() {
  return <PerfumeCard perfume={tomFord} index={1} />
}

export function Favorited() {
  return <PerfumeCard perfume={chanel} isFav onFavToggle={() => {}} />
}

export function MatchesAromaType() {
  return <PerfumeCard perfume={tomFord} index={1} aromaMatchColor="#8a5a1f" />
}
