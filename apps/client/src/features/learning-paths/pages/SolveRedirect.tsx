import { Navigate, useParams } from 'react-router';

/**
 * Old `/solve` URL. Replaces itself with the task route. The raw params are kept,
 * so invalid ids end in the task page's not-found state.
 */
export function SolveRedirect() {
  const { userPathId = '', taskId = '' } = useParams();
  return (
    <Navigate
      replace
      to={`/learning-path/user/${encodeURIComponent(userPathId)}/task/${encodeURIComponent(taskId)}`}
    />
  );
}
