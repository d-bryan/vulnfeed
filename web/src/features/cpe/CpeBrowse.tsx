import { Chip, Link, Paper, Stack, Typography } from '@mui/material';
import { Link as RouterLink } from 'react-router';
import { CpeLink } from '../../components/EntityLinks';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';
import { unescapeWfn } from './wfn';

function VendorProducts() {
  const { cpeApi } = useApis();
  const params = { limit: 50 };
  const paged = useSdkInfiniteQuery({
    api: cpeApi,
    label: 'CpeApi.listCpeVendorProducts',
    params,
    run: (api, cursor) => api.listCpeVendorProducts({ ...params, cursor }),
  });
  return (
    <>
      <Stack direction="row" sx={{ mb: 2 }}>
        <TryChip
          label={`${unescapeWfn(examples.cpeVendor)} / ${unescapeWfn(examples.cpeProduct)}`}
          to={paths.cpeProduct(examples.cpeVendor, examples.cpeProduct)}
        />
      </Stack>
      <SdkCallCard label="CpeApi.listCpeVendorProducts" params={params} />
      <PagedResults paged={paged} empty="No CPE dictionary is loaded.">
        {(pairs) => (
          <Paper
            variant="outlined"
            sx={{
              p: 2,
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(240px, 1fr))',
              gap: 0.75,
            }}
          >
            {pairs.map((p) => (
              <Link
                key={`${p.vendor}/${p.product}`}
                component={RouterLink}
                to={paths.cpeProduct(p.vendor, p.product)}
                sx={{ overflowWrap: 'anywhere' }}
              >
                {unescapeWfn(p.vendor)} / {unescapeWfn(p.product)}
              </Link>
            ))}
          </Paper>
        )}
      </PagedResults>
    </>
  );
}

function ProductCpes({ vendor, product }: { vendor: string; product: string }) {
  const { cpeApi } = useApis();
  const params = { vendor, product, limit: 50 };
  const paged = useSdkInfiniteQuery({
    api: cpeApi,
    label: 'CpeApi.listCpes',
    params,
    run: (api, cursor) => api.listCpes({ ...params, cursor }),
  });
  return (
    <>
      <Typography sx={{ mb: 1 }}>
        <Link component={RouterLink} to={paths.cpeBrowse()}>
          ← all vendor/product pairs
        </Link>
      </Typography>
      <Typography variant="h2" sx={{ mb: 1 }}>
        {unescapeWfn(vendor)} / {unescapeWfn(product)}
      </Typography>
      <SdkCallCard label="CpeApi.listCpes" params={params} />
      <PagedResults
        paged={paged}
        empty={`No CPEs for ${unescapeWfn(vendor)} / ${unescapeWfn(product)}.`}
      >
        {(cpes) => (
          <Paper variant="outlined" sx={{ p: 2 }}>
            <Stack spacing={0.75}>
              {cpes.map((c) => (
                <Stack key={c.uri} direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                  <CpeLink uri={c.uri} label={c.formattedString} />
                  {c.deprecated && <Chip size="small" label="deprecated" variant="outlined" />}
                </Stack>
              ))}
            </Stack>
          </Paper>
        )}
      </PagedResults>
    </>
  );
}

/** Vendor/product pairs, then a pair's CPEs. */
export function CpeBrowse({ vendor, product }: { vendor?: string; product?: string }) {
  return vendor && product ? <ProductCpes vendor={vendor} product={product} /> : <VendorProducts />;
}
