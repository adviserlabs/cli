.. Adviser Labs CLI documentation master file, created by
   sphinx-quickstart on Mon Jan 27 11:39:23 2025.
   You can adapt this file completely to your liking, but it should at least
   contain the root `toctree` directive.

Adviser Labs CLI documentation
==============================

The Adviser Labs CLI is your portal into the Adviser platform via commandline interface.
If you usually run your simulations, jobs, etc via the commandline, then this provides a
simple and natural extension to how you work.

Installation Options
-------------------

The CLI can be installed in multiple ways:

1. **Standard Installation**: Build and install using ``make`` command
2. **Container Installation**: Use ``make containercli`` to create a minimal Alpine Linux container with the CLI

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

