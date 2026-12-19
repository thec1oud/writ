package spec_test

import "testing"

func TestDecoding(t *testing.T) {
	t.Run("a field or key that breaks the spec's structure is refused, naming its path", func(t *testing.T) {
		t.Skip("drafted: refuses an unknown field or a duplicate key, naming its path")

		// GIVEN each spec foo, one case each:
		//   a field bar under services.baz that no type declares,
		//   the key bar twice under services.baz
		// spec := testkit.SpecYAML(t, "foo", document)

		// WHEN foo is decoded
		// _, err := spec.Decode(spec)

		// THEN it is refused
		// AND the error names the path services.baz.bar
	})

	t.Run("anchors, aliases, merge keys and explicit tags are refused before anything is expanded", func(t *testing.T) {
		t.Skip("drafted: refuses anchors, aliases, merge keys and tags without expanding them")

		// GIVEN each spec foo, one case each:
		//   an anchor &bar,
		//   an alias *bar,
		//   a merge key <<,
		//   an explicit tag !!str,
		//   nine levels of aliases, each repeating the last nine times

		// WHEN foo is decoded

		// THEN it is refused, naming the line
		// AND the decoder's memory stays within the spec's size limit
	})

	t.Run("a value of the wrong type is refused rather than converted", func(t *testing.T) {
		t.Skip("drafted: refuses a value of the wrong type rather than converting it")

		// GIVEN each spec foo, one case each:
		//   the number 1 where a string is declared,
		//   yes, on and y where a boolean is declared,
		//   the string "1" where a number is declared,
		//   a sexagesimal 1:20 where a number is declared

		// WHEN foo is decoded

		// THEN it is refused, naming the path and the declared type
	})

	t.Run("a document over the size limit is refused before it is parsed", func(t *testing.T) {
		t.Skip("drafted: refuses a document over the size limit before parsing it")

		// GIVEN a spec foo one byte longer than the size limit

		// WHEN foo is decoded

		// THEN it is refused, naming the limit
		// AND the parser never read past the limit
	})

	t.Run("a stream of more than one document is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a stream of more than one document")

		// GIVEN a valid spec foo followed by --- and a second document bar

		// WHEN foo is decoded

		// THEN it is refused
		// AND bar is not silently ignored
	})
}

func TestIdentifiers(t *testing.T) {
	t.Run("a name holding a control, bidirectional or invisible character is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a name holding a control, bidirectional or invisible character")

		// GIVEN each name foo with one character inserted, one case each:
		//   U+0007 (bell), U+001B (escape), U+007F (delete),
		//   U+202E (right-to-left override), U+2066 (left-to-right isolate),
		//   U+200B (zero-width space), U+2060 (word joiner),
		//   U+FEFF (byte order mark), U+E0041 (tag latin capital A)
		// AND foo used as the name of an application, an environment, a
		// target, a step and a secret reference

		// WHEN the spec is decoded

		// THEN it is refused
		// AND the error names the path and the code point, escaped
	})
}

func TestValidating(t *testing.T) {
	t.Run("a spec the generated schema refuses is refused, naming the schema's reason", func(t *testing.T) {
		t.Skip("drafted: refuses a spec the schema refuses, naming the reason")

		// GIVEN a spec foo whose step bar has no check
		// AND the schema generated from the Go types requires one

		// WHEN foo is validated
		// err := spec.Validate(decoded, schema)

		// THEN it is refused, naming steps.bar.check
	})

	t.Run("a spec using a plugin is validated against that plugin's schema fragment too", func(t *testing.T) {
		t.Skip("drafted: validates a spec against the fragments of the plugins it uses")

		// GIVEN a plugin foo contributing a fragment that requires bar
		// AND a spec using foo without bar

		// WHEN the spec is validated

		// THEN it is refused, naming the path to bar and the plugin foo
	})

	t.Run("a plugin's fragment cannot change any field writ itself declares", func(t *testing.T) {
		t.Skip("drafted: a plugin fragment cannot change writ's own fields")

		// GIVEN a plugin foo whose fragment redeclares the field services

		// WHEN its fragment is merged into the schema

		// THEN the merge is refused, naming foo and services
	})
}

func TestSchema(t *testing.T) {
	t.Run("the committed schema is the one generated from the Go types", func(t *testing.T) {
		t.Skip("drafted: the committed schema matches the one generated from the Go types")

		// GIVEN the schema committed in the repository
		// committed := testkit.CommittedSchema(t)

		// WHEN the schema is generated from the Go types
		// generated := spec.Schema()

		// THEN the two are identical
	})
}

func TestInputs(t *testing.T) {
	t.Run("a value the spec does not name is never read from the environment", func(t *testing.T) {
		t.Skip("drafted: never reads an unnamed value from the environment")

		// GIVEN a spec foo whose input bar has no value
		// AND an environment variable named bar, holding baz

		// WHEN foo is decoded and its inputs resolved

		// THEN it is refused, naming the missing input bar
		// AND baz appears in no result
	})

	t.Run("a relative path resolves against the spec's directory, never the working directory", func(t *testing.T) {
		t.Skip("drafted: resolves a relative path against the spec's directory")

		// GIVEN a spec in directory foo naming the relative path bar
		// AND a working directory baz, which also holds a file bar

		// WHEN the path is resolved

		// THEN it is foo/bar
	})

	t.Run("a secret without a declared delivery mode is delivered as a credential", func(t *testing.T) {
		t.Skip("drafted: delivers a secret as a credential unless it declares a mode")

		// GIVEN a spec with a secret reference foo that declares no mode

		// WHEN the spec is decoded

		// THEN foo's mode is credential
	})

	t.Run("a secret is accepted only as a reference to a store", func(t *testing.T) {
		t.Skip("drafted: accepts a secret only as a reference to a store")

		// GIVEN a spec whose secret foo is given a literal value bar

		// WHEN the spec is decoded

		// THEN it is refused, naming foo
		// AND bar appears in no error or log
	})
}

func TestVersion(t *testing.T) {
	t.Run("a spec of an unknown format version is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an unknown format version")

		// GIVEN a spec foo whose writ field is, one case each:
		//   2,
		//   missing

		// WHEN foo is decoded

		// THEN it is refused, naming the version writ reads
	})
}

func TestNames(t *testing.T) {
	t.Run("a name outside the identifier grammar is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a name outside the identifier grammar")

		// GIVEN a spec naming a service, one case each:
		//   Foo, with a capital,
		//   1foo, starting with a digit,
		//   foo:bar, with a colon,
		//   foo.bar, with a dot,
		//   a name of 64 characters

		// WHEN the spec is decoded

		// THEN it is refused, naming the path and the grammar
	})

	t.Run("a service and a step cannot share a name", func(t *testing.T) {
		t.Skip("drafted: refuses a service and a step with one name")

		// GIVEN a spec with the service foo and the step foo

		// WHEN the spec is decoded

		// THEN it is refused, naming services.foo and steps.foo
	})
}

func TestReferences(t *testing.T) {
	t.Run("a reference to something the spec does not declare is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a reference to an undeclared name")

		// GIVEN a spec referring, one case each, to:
		//   the undeclared input foo, as {input: foo},
		//   the undeclared secret foo, from a service,
		//   the undeclared artifact foo, from a service,
		//   the undeclared step foo, from an edge,
		//   bar:baz, where bar is a service and baz is not a built-in step,
		//   bar::install

		// WHEN the spec is decoded

		// THEN it is refused, naming the path and the reference
	})

	t.Run("an input is used only as a whole item, never inside a string", func(t *testing.T) {
		t.Skip("drafted: takes an input only as a whole item")

		// GIVEN a spec whose step foo runs, one case each:
		//   [bar, {input: baz}],
		//   ["bar ${baz}"], which is plain text
		// AND the input baz given the value qux

		// WHEN the spec is decoded and its inputs resolved

		// THEN the first runs bar with qux as its own argument
		// AND the second runs the text bar ${baz}, unchanged
	})

	t.Run("a secret reaches each consumer in the form it names", func(t *testing.T) {
		t.Skip("drafted: records each consumer's form of a secret")

		// GIVEN the secret foo, received by the service bar as a credential named baz
		// AND by the step qux as the environment variable QUUX

		// WHEN the spec is decoded

		// THEN bar's form is the credential baz and qux's the variable QUUX
		// AND a consumer naming no form receives a credential named foo
	})

	t.Run("a file form that leaves its directory, or an invalid variable name, is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a file form leaving its directory or a bad variable name")

		// GIVEN the secret foo received, one case each:
		//   as the file ../bar,
		//   as the file /bar,
		//   as the environment variable 1BAR,
		//   as the environment variable BAR=BAZ

		// WHEN the spec is decoded

		// THEN it is refused, naming the path and the form
	})
}

func TestReleasePaths(t *testing.T) {
	t.Run("a relative program path needs the node to name its artifact", func(t *testing.T) {
		t.Skip("drafted: refuses a relative path in a node that names no artifact")

		// GIVEN a step foo running bin/bar, one case each:
		//   naming the artifact baz (accepted),
		//   naming no artifact

		// WHEN the spec is decoded

		// THEN only the first is accepted
		// AND the refusal names steps.foo.run
	})
}

func TestRunners(t *testing.T) {
	t.Run("a release step's runner is a role or a target, and a target step has neither", func(t *testing.T) {
		t.Skip("drafted: accepts a runner role or target on release steps only")

		// GIVEN a step foo, one case each:
		//   of release scope with the runner role bar (accepted),
		//   of release scope with the runner target baz (accepted),
		//   of release scope with no runner,
		//   of target scope with a runner

		// WHEN the spec is decoded

		// THEN only the first two are accepted
		// AND each refusal names steps.foo
	})
}

func TestValues(t *testing.T) {
	t.Run("a duration or a batch that cannot be read is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an unreadable duration or batch")

		// GIVEN a spec whose environment foo has, one case each:
		//   the plan lifetime 4 hours,
		//   the plan lifetime -1h,
		//   batch sizes [],
		//   batch sizes [0],
		//   max_failures -1

		// WHEN the spec is decoded

		// THEN it is refused, naming the path and what it expects
	})
}
