// What the apps ask to learn whether a newer version is out: the newest
// release, its notes and where to download it. Written when the site is
// built, which it is when a release is published.
import { latestRelease, github } from '../lib/release.mjs';

export async function GET() {
  const r = await latestRelease();
  const body = {
    version: r.version,
    date: r.date,
    notes: `${github}/releases/tag/v${r.version}`,
    download: 'https://interlinea.dev/#download',
  };
  return new Response(JSON.stringify(body) + '\n', { headers: { 'content-type': 'application/json' } });
}
