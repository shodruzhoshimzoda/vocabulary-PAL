export const PASSWORD_MIN = 8
export const PASSWORD_MAX = 64

// Те же правила, что на сервере (internal/domain/word/user.go): сервер всё равно проверяет их заново
export function passwordRules(password) {
  return [
    {
      id: 'length',
      label: `От ${PASSWORD_MIN} до ${PASSWORD_MAX} символов`,
      ok: password.length >= PASSWORD_MIN && password.length <= PASSWORD_MAX,
    },
    { id: 'upper', label: 'Заглавная буква (A-Z)', ok: /[A-Z]/.test(password) },
    { id: 'digit', label: 'Цифра', ok: /[0-9]/.test(password) },
    {
      id: 'special',
      label: 'Спецсимвол, например ! @ # $ %',
      ok: /[\x21-\x2f\x3a-\x40\x5b-\x60\x7b-\x7e]/.test(password),
    },
    {
      id: 'chars',
      label: 'Только английские буквы, цифры и символы, без пробелов',
      ok: /^[\x21-\x7e]*$/.test(password),
    },
  ]
}