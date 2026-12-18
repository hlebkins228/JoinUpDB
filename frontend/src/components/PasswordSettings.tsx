import { useState, type FormEvent } from 'react';
import { changePassword } from '../api/users';
import { Field } from './Field';
import { TextInput } from './inputs';

export function PasswordSettings() {
  const [current, setCurrent] = useState('');
  const [next, setNext] = useState('');
  const [repeat, setRepeat] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setSuccess(false);
    if (next !== repeat) {
      setError('пароли не совпадают');
      return;
    }
    setBusy(true);
    setError('');
    try {
      await changePassword(current, next);
      setCurrent('');
      setNext('');
      setRepeat('');
      setSuccess(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={onSubmit} style={{ gridColumn: -2 }}>
      <h3>смена пароля</h3>
      {error && <div className="alert">{error}</div>}
      {success && <p role="status">пароль изменён</p>}
      <Field label="текущий пароль">
        <TextInput type="password" autoComplete="current-password" value={current} onChange={setCurrent} required />
      </Field>
      <Field label="новый пароль" hint="минимум 6 символов">
        <TextInput type="password" autoComplete="new-password" value={next} onChange={setNext} minLength={6} required />
      </Field>
      <Field label="повторите новый пароль">
        <TextInput type="password" autoComplete="new-password" value={repeat} onChange={setRepeat} required />
      </Field>
      <div className="row-end">
        <button className="btn btn-sm" type="submit" disabled={busy}>изменить пароль</button>
      </div>
    </form>
  );
}
