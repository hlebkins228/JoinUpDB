import { useState, type FormEvent } from 'react';
import { requestTwoFactor, confirmTwoFactor } from '../api/auth';
import { useAuth } from '../auth/AuthContext';
import { Field } from './Field';
import { TextInput } from './inputs';

export function TwoFactorSettings() {
  const { user, refreshUser } = useAuth();
  const activeEmail = user?.two_factor_email;
  const [email, setEmail] = useState('');
  const [challenge, setChallenge] = useState('');
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  function reset() {
    setChallenge('');
    setCode('');
    setError('');
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      if (challenge) {
        await confirmTwoFactor(challenge, code);
        reset();
        setEmail('');
        await refreshUser();
      } else {
        const res = await requestTwoFactor(activeEmail ? '' : email.trim());
        setChallenge(res.challenge);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={onSubmit} style={{ gridColumn: -2 }}>
      <h3>двухфакторная авторизация</h3>
      {error && <div className="alert">{error}</div>}
      {challenge ? (
        <Field label="код из письма" hint={`отправлен на ${activeEmail || email}, действует 5 минут`}>
          <TextInput value={code} onChange={setCode} inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}" required />
        </Field>
      ) : activeEmail ? (
        <p>включена для {activeEmail}</p>
      ) : (
        <Field label="почта" hint="при входе на эту почту придёт код подтверждения">
          <TextInput type="email" value={email} onChange={setEmail} required disabled={busy} />
        </Field>
      )}
      <div className="row-end">
        {challenge && <button className="btn btn-sm" type="button" disabled={busy} onClick={reset}>отмена</button>}
        <button className="btn btn-sm" type="submit" disabled={busy}>
          {challenge ? 'подтвердить' : activeEmail ? 'отключить' : 'подключить'}
        </button>
      </div>
    </form>
  );
}
