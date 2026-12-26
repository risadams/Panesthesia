/** Languages to offer, many of them because their words are long, tall or run the other way. */
const CODES = ['ar-EG', 'bn-BD', 'cs-CZ', 'da-DK', 'de-DE', 'el-GR', 'en-GB', 'en-US', 'es-ES', 'es-MX', 'fa-IR', 'fi-FI', 'fr-FR', 'he-IL', 'hi-IN', 'hu-HU', 'id-ID', 'it-IT', 'ja-JP', 'ko-KR', 'nl-NL', 'no-NO', 'pl-PL', 'pt-BR', 'pt-PT', 'ro-RO', 'ru-RU', 'sv-SE', 'th-TH', 'tr-TR', 'uk-UA', 'ur-PK', 'vi-VN', 'zh-CN', 'zh-TW']

const names = new Intl.DisplayNames('en', { type: 'language' })
export const LANGUAGES = CODES.map((code) => ({ code, name: names.of(code) ?? code }))

/** Every time zone that this computer knows. */
export const ZONES: string[] = Intl.supportedValuesOf('timeZone')

/** Places to offer: one on each side of the world and the equator, and one where the longitude changes sign. */
export const PLACES = [
  { name: 'Auckland', at: '-36.85, 174.76' },
  { name: 'Berlin', at: '52.52, 13.40' },
  { name: 'Cairo', at: '30.04, 31.24' },
  { name: 'Greenwich', at: '51.48, 0.00' },
  { name: 'Mumbai', at: '19.08, 72.88' },
  { name: 'New York', at: '40.71, -74.01' },
  { name: 'São Paulo', at: '-23.55, -46.63' },
  { name: 'Tokyo', at: '35.68, 139.69' },
]
