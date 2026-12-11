import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState, type FormEvent } from 'react';

import { api } from '../api/client';
import type { RepositoryIdentity } from '../api/types';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { Field } from '../components/Field';
import { useToast } from '../components/ToastHost';
import { errorDescription } from '../lib/errorDisplay';

export function repositoryIdentityQuery(repositoryId: string) {
  return {
    queryKey: ['repository-identity', repositoryId],
    queryFn: () => api.repositoryIdentity(repositoryId),
  } as const;
}

/**
 * Who the next commit is made as, said above the button that makes it.
 *
 * A commit carries a name and an address for good: once it is pushed, the
 * wrong one is a history rewrite away from being fixed. The common way to get
 * it wrong is a machine used for two kinds of work, so the line also says when
 * the repository has an identity of its own, and offers to give it one.
 */
export function CommitIdentityLine({ repositoryId }: { repositoryId: string }) {
  const identity = useQuery(repositoryIdentityQuery(repositoryId));
  const [editing, setEditing] = useState(false);

  if (identity.data === undefined) {
    return null;
  }
  const { author, committer, refused, guessed, local } = identity.data;
  const warn = refused !== undefined || guessed;
  const separateCommitter = committer.name !== author.name || committer.email !== author.email;

  return (
    <>
      {/* Inline rather than a row of flex items: the commit column is
          narrow, and a truncated address is the one part of this line that
          has to be read whole. The text wraps and the button follows it. */}
      <p className={warn ? 'text-2xs text-warning' : 'text-2xs text-ink-subtle'}>
        {refused !== undefined ? (
          <>git will not make a commit here: {refused}.</>
        ) : (
          <>
            Committing as <Person person={author} />
            {guessed
              ? ", which git made up from this computer's account"
              : local && ', set for this repository'}
            {separateCommitter && (
              <>
                , committed by <Person person={committer} />
              </>
            )}
            .
          </>
        )}{' '}
        <button
          type="button"
          onClick={() => setEditing(true)}
          className="rounded-sm text-accent underline-offset-2 outline-none hover:underline focus-visible:focus-ring"
        >
          {warn ? 'Set…' : 'Change…'}
        </button>
      </p>

      {editing && (
        <RepositoryIdentityDialog
          repositoryId={repositoryId}
          identity={identity.data}
          onClose={() => setEditing(false)}
        />
      )}
    </>
  );
}

function Person({ person }: { person: { name: string; email: string } }) {
  return (
    <>
      <span className="text-ink-muted">{person.name}</span> &lt;{person.email}&gt;
    </>
  );
}

/**
 * Gives one repository an identity of its own, or takes it away.
 *
 * Saved in the repository's own configuration, so it changes nothing
 * anywhere else; the global identity in Git preferences stays the one every
 * other repository falls back to.
 */
function RepositoryIdentityDialog({
  repositoryId,
  identity,
  onClose,
}: {
  repositoryId: string;
  identity: RepositoryIdentity;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const toast = useToast();
  const [name, setName] = useState(identity.name);
  const [email, setEmail] = useState(identity.email);

  const settle = (next: RepositoryIdentity, title: string) => {
    queryClient.setQueryData(repositoryIdentityQuery(repositoryId).queryKey, next);
    toast.push({ tone: 'success', title });
    onClose();
  };
  const report = (error: Error) =>
    toast.push({
      tone: 'danger',
      title: 'Could not change the identity',
      detail: errorDescription(error),
    });

  const save = useMutation({
    mutationFn: () => api.setRepositoryIdentity(repositoryId, name, email),
    onSuccess: (next) => settle(next, 'Identity saved for this repository'),
    onError: report,
  });
  const clear = useMutation({
    mutationFn: () => api.clearRepositoryIdentity(repositoryId),
    onSuccess: (next) => settle(next, 'This repository uses the global identity again'),
    onError: report,
  });
  const busy = save.isPending || clear.isPending;

  const onSubmit = (event: FormEvent) => {
    event.preventDefault();
    save.mutate();
  };

  return (
    <Dialog
      open
      onClose={onClose}
      busy={busy}
      title="Identity for this repository"
      description="The name and email recorded in every commit made in this repository. They are saved in its own configuration, with git config --local; every other repository keeps the global identity from Git preferences."
    >
      <form className="flex flex-col gap-3" onSubmit={onSubmit}>
        {/* Said because the line in the commit box would not move: the
            settings it names outrank these for their half of a commit. */}
        {identity.overridden && (
          <p className="text-2xs text-ink-subtle">
            git&apos;s configuration also sets author.* or committer.*, which outrank these for the
            half of each commit they name.
          </p>
        )}
        <Field
          label="user.name"
          value={name}
          onChange={(event) => setName(event.target.value)}
          autoComplete="name"
          required
          disabled={busy}
        />
        <Field
          label="user.email"
          type="email"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          autoComplete="email"
          required
          disabled={busy}
        />
        <div className="flex flex-wrap justify-end gap-2">
          {identity.local && (
            <Button
              type="button"
              variant="ghost"
              loading={clear.isPending}
              disabled={save.isPending}
              onClick={() => clear.mutate()}
            >
              Use the global identity
            </Button>
          )}
          <Button type="button" variant="ghost" onClick={onClose} disabled={busy}>
            Cancel
          </Button>
          <Button
            type="submit"
            variant="primary"
            loading={save.isPending}
            disabled={clear.isPending}
          >
            Save for this repository
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
