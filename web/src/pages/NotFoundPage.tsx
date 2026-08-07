/**
 * NotFound page. Shown for any unmatched route.
 */

import { Link } from 'react-router-dom';
import { PageHeader } from '../components';

export function NotFoundPage() {
  return (
    <div className="page">
      <PageHeader title="Not found" subtitle="The page you requested does not exist." />
      <p>
        <Link to="/">Go to the dashboard</Link>.
      </p>
    </div>
  );
}
