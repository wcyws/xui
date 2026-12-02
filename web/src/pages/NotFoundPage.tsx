/**
 * NotFound page. Shown for any unmatched route.
 */

import { Link } from 'react-router-dom';
import { PageHeader } from '../components';

export function NotFoundPage() {
  return (
    <div className="page">
      <PageHeader title="未找到" subtitle="找不到所请求的页面。" />
      <p>
        <Link to="/dashboard">返回运行总览</Link>.
      </p>
    </div>
  );
}
