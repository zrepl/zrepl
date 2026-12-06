Single-File Recovery
====================

To recover a single file from a zrepl-managed ZFS snapshot:

1. Locate the snapshot on the receiving side (for example under ``<sink_root>/<dataset>@<snapshot>``).
2. Mount or access the hidden ``.zfs/snapshot/<snapshot>`` directory:

   .. code-block:: bash

      ls /tank/zrepl/sink/host/data/.zfs/snapshot/
      cp /tank/zrepl/sink/host/data/.zfs/snapshot/zrepl_20260101_000000_000/path/to/file /tmp/recovered-file

3. Verify the recovered file's contents and copy it back to the original host.
