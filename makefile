#!/bin/bash

MOCK_PREFIX=mock_
SRC_DIR=.


# Generate mocks for all interfaces in the project
mockgen-all:
	 @find $(SRC_DIR) -name "*.go" \
	  ! -path "*/mocks/*" \
	  ! -name "*_test.go" | while read file; do \
		echo "Read File $$file"; \
		if grep -Eq "type [A-Z][a-zA-Z0-9_]* interface {" $$file; then \
		 pkg_dir=$$(dirname $$file); \
		 pkg_name=$$(basename $$pkg_dir); \
		 mock_dir=$$pkg_dir; \
		 mockfile=$$mock_dir/$(MOCK_PREFIX)$$(basename $$file); \
		 echo "Generating mock for $$fXile -> $$mockfile"; \
		 mockgen -source $$file -destination $$mockfile -package $$pkg_name; \
		fi; \
	 done
	 echo "Mocks generated successfully."

mockgen:
	 @git diff --name-only --diff-filter=AM | grep "\.go$$" | grep -vE "(_test\.go|/mocks/)" | while read file; do \
		  echo "Read File $$file"; \
		  if grep -Eq "type [A-Z][a-zA-Z0-9_]* interface {" $$file; then \
		   pkg_dir=$$(dirname $$file); \
		   pkg_name=$$(basename $$pkg_dir); \
		   mock_dir=$$pkg_dir; \
		   mockfile=$$mock_dir/$(MOCK_PREFIX)$$(basename $$file); \
		   echo "Generating mock for $$fXile -> $$mockfile"; \
		   mockgen -source $$file -destination $$mockfile -package $$pkg_name; \
		  fi; \
		done
	 echo "Mocks generated successfully."
