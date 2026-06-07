import {useCallback, useState} from 'react';
import type {KeyboardEvent} from 'react';

export function useDirectionalSelection(itemCount: number) {
  const [selectedIndex, setSelectedIndex] = useState(0);

  const handleKeyDown = useCallback(
    (event: KeyboardEvent<HTMLElement>) => {
      if (itemCount === 0) {
        return;
      }
      if (event.key === 'ArrowRight') {
        setSelectedIndex((current) => Math.min(current + 1, itemCount - 1));
      }
      if (event.key === 'ArrowLeft') {
        setSelectedIndex((current) => Math.max(current - 1, 0));
      }
    },
    [itemCount]
  );

  return {
    selectedIndex,
    handleKeyDown
  };
}
