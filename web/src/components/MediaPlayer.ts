export function mountYouTubeEmbed(
  parent: HTMLElement,
  embedUrl: string,
  label: string,
): void {
  const slot = document.createElement('div');
  slot.className = 'citation-media';

  const load = document.createElement('button');
  load.type = 'button';
  load.className = 'citation-embed-load';
  load.textContent = 'Load video';
  load.setAttribute('aria-label', label);

  load.addEventListener('click', () => {
    load.remove();
    const frame = document.createElement('iframe');
    frame.src = embedUrl;
    frame.className = 'citation-youtube-embed';
    frame.title = label;
    frame.setAttribute('loading', 'lazy');
    frame.setAttribute('referrerpolicy', 'strict-origin-when-cross-origin');
    frame.setAttribute(
      'allow',
      'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture',
    );
    frame.setAttribute('allowfullscreen', '');
    slot.append(frame);
  });

  slot.append(load);
  parent.append(slot);
}

export function mountAudioPlayer(
  parent: HTMLElement,
  audioSrc: string,
  startSec: number,
  label: string,
): void {
  const slot = document.createElement('div');
  slot.className = 'citation-media';

  const load = document.createElement('button');
  load.type = 'button';
  load.className = 'citation-embed-load';
  load.textContent = 'Load audio';
  load.setAttribute('aria-label', label);

  load.addEventListener('click', () => {
    load.remove();
    const audio = document.createElement('audio');
    audio.controls = true;
    audio.src = audioSrc;
    audio.className = 'citation-audio';
    audio.setAttribute('aria-label', label);

    const playFrom = document.createElement('button');
    playFrom.type = 'button';
    playFrom.className = 'citation-play-from';
    playFrom.textContent = 'Play from here';

    const seekAndPlay = (): void => {
      if (startSec <= 0) {
        void audio.play();
        return;
      }
      const apply = (): void => {
        audio.currentTime = startSec;
        void audio.play();
      };
      if (audio.readyState >= 1) {
        apply();
      } else {
        audio.addEventListener('loadedmetadata', apply, { once: true });
      }
    };

    playFrom.addEventListener('click', seekAndPlay);

    slot.append(audio, playFrom);
  });

  slot.append(load);
  parent.append(slot);
}