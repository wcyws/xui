#!/usr/bin/env bash
# Copyable reproduction commands for ABSENT Reference checkouts only.
# Each line clones and detaches HEAD at the exact recorded commit
# (pinned_commit preferred, else verification.latest_seen_commit).
# Generated read-only by ZSB-A11; not executed by this tool; review before running.
git clone --no-checkout https://github.com/MHSanaei/3x-ui reference_projects/MHSanaei__3x-ui && git -C reference_projects/MHSanaei__3x-ui checkout -q 3883882726b708e8b3984b14152db8595d628c01
git clone --no-checkout https://github.com/remnawave/panel reference_projects/remnawave__panel && git -C reference_projects/remnawave__panel checkout -q 01ac1ca58fd21705ec50932a9f2478d4a652d540
git clone --no-checkout https://github.com/xeefei/X-Panel reference_projects/xeefei__X-Panel && git -C reference_projects/xeefei__X-Panel checkout -q 2448d1bcbe2056e3014a6fef38ad095755fd1dd2
git clone --no-checkout https://github.com/XTLS/Xray-install reference_projects/XTLS__Xray-install && git -C reference_projects/XTLS__Xray-install checkout -q e741a4f56d368afbb9e5be3361b40c4552d3710d
git clone --no-checkout https://github.com/go-acme/lego reference_projects/go-acme__lego && git -C reference_projects/go-acme__lego checkout -q 2a58c3522708e4c7393a67be691bd0c3a16d8441
git clone --no-checkout https://github.com/bin456789/reinstall reference_projects/bin456789__reinstall && git -C reference_projects/bin456789__reinstall checkout -q 27dd00c0784bc39fbc91f6fd6cfec500a4903bd4
