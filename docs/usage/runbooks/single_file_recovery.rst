.. _usage-single-file-recovery:

Single-File Recovery
~~~~~~~~~~~~~~~~~~~~

Replicated filesystems on the receiving side have ``mountpoint=none`` by default.
Modifying the mountpoint or mounting the received filesystem directly can cause
zrepl replication to fail with ``has been modified since most recent snapshot``.

To recover a single file from a received snapshot without disturbing replication:

1. Clone the target snapshot to a temporary filesystem with a mountpoint:

   .. code-block:: bash

       zfs clone -o mountpoint=/tmp/zrepl-recover pool/sink/fs@snapshot pool/recover-tmp

2. Copy the file(s) you need from ``/tmp/zrepl-recover``.
3. Destroy the temporary clone when finished:

   .. code-block:: bash

       zfs destroy pool/recover-tmp

.. NOTE::

    While the clone exists, zrepl will not be able to prune the cloned snapshot
    on the receiving side (``zfs destroy`` on that snapshot will fail until the
    clone is destroyed).
