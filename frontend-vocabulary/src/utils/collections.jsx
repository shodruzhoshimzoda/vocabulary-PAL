import { BookOpen, Film, Folder,Gamepad2 ,Tv } from 'lucide-react'

export const KIND_OPTIONS = [
  { value: 'movie', label: 'Movie' },
  { value: 'series', label: 'Series' },
  { value: 'book', label: 'Book' },
  { value: 'game', label: 'Game' },
  { value: 'other', label: 'Other' },
]

export const KIND_ICONS = { movie: Film, series: Tv, book: BookOpen, other: Folder , game : Gamepad2}

export const KIND_LABELS = Object.fromEntries(KIND_OPTIONS.map((k) => [k.value, k.label]))