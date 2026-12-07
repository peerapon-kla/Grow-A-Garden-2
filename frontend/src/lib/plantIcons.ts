const icons = import.meta.glob<string>('../assets/plants/*.png', {
  eager: true,
  import: 'default',
  query: '?url&no-inline',
})

export function plantIconUrl(plantId: string): string | undefined {
  return icons[`../assets/plants/${plantId}.png`]
}
