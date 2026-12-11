import { useRef, type ChangeEvent } from 'react';

interface UploadEventCoverProps {
  src: string | null;
  editable: boolean;
  onPicked(file: File, previewUrl: string): void;
}

export function UploadEventCover({
  src,
  editable,
  onPicked,
}: UploadEventCoverProps) {
  const inputRef = useRef<HTMLInputElement | null>(null);

  function pick() {
    if (!editable) return;
    inputRef.current?.click();
  }

  function onChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (ev) => {
      const previewUrl =
        typeof ev.target?.result === 'string' ? ev.target.result : '';
      onPicked(file, previewUrl);
    };
    reader.readAsDataURL(file);
  }

  return (
    <div
      className="avatar-event-lg"
      onClick={pick}
      style={{ cursor: editable ? 'pointer' : 'default' }}
    >
      {src ? (
        <img src={src} alt="" />
      ) : (
        <span style={{ color: 'var(--fg-30)' }}>
          {editable ? '+ загрузить обложку' : 'без обложки'}
        </span>
      )}
      {editable && (
        <input
          ref={inputRef}
          type="file"
          accept="image/*"
          onChange={onChange}
          style={{ display: 'none' }}
        />
      )}
    </div>
  );
}
