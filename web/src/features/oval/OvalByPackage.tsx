import { Box, Button, TextField } from '@mui/material';
import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';
import { DefinitionsTable } from './DefinitionsTable';

/** Families whose feeds give an architecture; the others ignore `arch`. */
const ARCH_FAMILIES = ['amazon', 'oracle', 'fedora'];

export function OvalByPackage({
  family,
  release,
  name,
  arch,
}: {
  family: string;
  release: string;
  name?: string;
  arch?: string;
}) {
  const navigate = useNavigate();
  const [pkg, setPkg] = useState(name ?? '');
  const [archText, setArchText] = useState(arch ?? '');
  const withArch = ARCH_FAMILIES.includes(family);
  const { ovalApi } = useApis();
  const params = {
    family,
    release,
    name: name ?? '',
    arch: withArch ? arch : undefined,
    limit: 25,
  };
  const paged = useSdkInfiniteQuery(
    {
      api: ovalApi,
      label: 'OvalApi.listOvalByPackage',
      params,
      run: (api, cursor) => api.listOvalByPackage({ ...params, cursor }),
    },
    { enabled: !!name },
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (!pkg.trim()) return;
    navigate(
      paths.oval({
        family,
        release,
        tab: 'package',
        name: pkg.trim(),
        arch: withArch ? archText.trim() || undefined : undefined,
      }),
    );
  };
  const tryPkg = family === examples.oval.family ? examples.oval.package : 'openssl';
  return (
    <>
      <Box
        component="form"
        onSubmit={submit}
        sx={{ display: 'flex', gap: 1, mb: 1, flexWrap: 'wrap' }}
      >
        <TextField
          label="Package name"
          size="small"
          value={pkg}
          onChange={(e) => setPkg(e.target.value)}
        />
        {withArch && (
          <TextField
            label="Architecture (optional)"
            size="small"
            value={archText}
            onChange={(e) => setArchText(e.target.value)}
            placeholder="x86_64"
          />
        )}
        <Button type="submit" variant="contained">
          Look up
        </Button>
        <TryChip
          label={tryPkg}
          to={paths.oval({ family, release, tab: 'package', name: tryPkg })}
        />
      </Box>
      {name && (
        <>
          <SdkCallCard label="OvalApi.listOvalByPackage" params={params} />
          <PagedResults
            paged={paged}
            empty={`No ${family} ${release} definition affects a package named ${name}.`}
          >
            {(defs) => <DefinitionsTable defs={defs} packageName={name} />}
          </PagedResults>
        </>
      )}
    </>
  );
}
