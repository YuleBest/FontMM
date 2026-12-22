import { writeFollowHans } from './fontFiles';
import { isFollowHansEnabled, setFollowHansEnabled } from './slots';

const followHansSwitch = document.getElementById('follow-hans-switch') as any;

function syncFollowHansSwitch(): void {
  if (followHansSwitch) followHansSwitch.selected = isFollowHansEnabled();
}

followHansSwitch?.addEventListener('change', () => {
  const enabled = Boolean(followHansSwitch.selected);
  setFollowHansEnabled(enabled);
  void writeFollowHans(enabled);
  document.dispatchEvent(new CustomEvent('fonts-changed'));
});

document.addEventListener('slots-rendered', syncFollowHansSwitch);
syncFollowHansSwitch();
