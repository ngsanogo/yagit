import { useState } from 'react';

import type { Repository } from '../api/types';
import { CloseButton } from '../components/CloseButton';
import { WarningIcon } from '../components/Icons';
import { readTrustAcknowledged, trustSignature, writeTrustAcknowledged } from './sessionStore';

/**
 * The programs a repository's own config has git run, said once.
 *
 * Opening a repository is trusting its .git/config, the same as running git in
 * it from a terminal: a filter, a signing program or an fsmonitor hook named
 * there runs. Somebody who wrote those settings knows; somebody who unpacked
 * the repository from an archive may not, and this is the only moment before
 * they run that anybody can tell them.
 *
 * Dismissed per path and per list of settings, so a reload does not repeat it
 * and a config that later names another program does.
 */
export function TrustBanner({ repository }: { repository: Repository }) {
  const settings = repository.trust_warnings;
  const signature = trustSignature(settings);
  const [dismissed, setDismissed] = useState(() =>
    readTrustAcknowledged(repository.path, signature),
  );

  if (settings.length === 0 || dismissed) {
    return null;
  }

  const dismiss = () => {
    writeTrustAcknowledged(repository.path, signature);
    setDismissed(true);
  };

  return (
    <div
      role="status"
      // The shape OperationBanner uses for the same weight of news: a leading
      // rule and a bottom rule across the full width, under the header.
      className="flex shrink-0 items-start gap-2 border-b border-l-2 border-warning bg-warning-soft px-3 py-2"
    >
      <WarningIcon className="mt-0.5 shrink-0 text-warning" />
      <p className="min-w-0 flex-1 text-xs text-ink">
        This repository&apos;s local configuration names programs git will run (
        {settings.map((setting, index) => (
          <span key={setting.key + index}>
            {index > 0 && ', '}
            {/* The key and not the value: the key says what kind of program
                and when it runs, and a command line in a sentence is noise. */}
            <code className="font-mono text-2xs" title={setting.value}>
              {setting.key}
            </code>
          </span>
        ))}
        ). Opening it is the same trust as running git in that directory.
      </p>
      <CloseButton label="Dismiss this warning" onClose={dismiss} />
    </div>
  );
}
