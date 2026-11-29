import type { OfficialCoreVersions } from '../api/types';

export function OfficialCoreVersionList({ observation }: { observation: OfficialCoreVersions }) {
  return <div>
    <p>官方版本观测页 · {observation.repository} · 读取时间 <time>{observation.read_at}</time></p>
    <ul>{observation.versions.map(version => <li key={version.tag}>
      {version.tag} · {version.prerelease ? '预发布版' : '正式版'} · {version.supported ? '支持的目标' : '不支持的目标'} · {version.published_at}
    </li>)}</ul>
  </div>;
}
