.. Adviser Labs CLI documentation master file, created by
   sphinx-quickstart on Mon Jan 27 11:39:23 2025.
   You can adapt this file completely to your liking, but it should at least
   contain the root `toctree` directive.

Adviser Labs CLI documentation
==============================

Add your content using ``reStructuredText`` syntax. See the
`reStructuredText <https://www.sphinx-doc.org/en/master/usage/restructuredtext/index.html>`_
documentation for details.


.. toctree::
   :maxdepth: 2
   :caption: Contents:

.. autoprogram:: main:parser
   :prog: adviser
.. autoprogram:: commands.cluster:parser
   :prog: cluster
.. autoprogram:: commands.invite:parser
   :prog: invite
.. autoprogram:: commands.job:parser
   :prog: job
.. autoprogram:: commands.login:parser
   :prog: login
.. autoprogram:: commands.run:parser
   :prog: run
.. autoprogram:: commands.signup:parser
   :prog: signup

.. autoprogram:: commands.cluster_commands.create:parser
   :prog: cluster create
.. autoprogram:: commands.cluster_commands.list:parser
   :prog: cluster list
.. autoprogram:: commands.cluster_commands.delete:parser
   :prog: cluster delete

