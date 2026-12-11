import { Avatar } from './Avatar';
import { imageUrl } from '../lib/imageUrl';
import type { EventMember } from '../types';

interface UserChipProps {
  user: EventMember;
  onOpenUser?: (id: number) => void;
}

export function UserChip({ user, onOpenUser }: UserChipProps) {
  const content = (
    <>
      <Avatar src={imageUrl(user.image_id)} name={user.name} size="sm" />
      <span>{user.name}</span>
    </>
  );

  if (!onOpenUser) {
    return <span className="user-chip">{content}</span>;
  }

  return (
    <button
      type="button"
      className="user-chip user-chip-button"
      onClick={(e) => {
        e.stopPropagation();
        onOpenUser(user.id);
      }}
    >
      {content}
    </button>
  );
}
