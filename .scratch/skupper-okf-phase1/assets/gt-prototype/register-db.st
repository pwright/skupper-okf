"Run this once to register the skupper-okf Lepiter database in GT's logical-database.properties.
 After running this, the database will appear in GT's sidebar on next startup.

 Run with:
   bin/GlamorousToolkit-cli GlamorousToolkit.image /path/to/register-db.st"

| props dbPath |
props := LeLogicalDatabaseProperties defaultForGlamorousToolkit.
dbPath := FileLocator home / 'repos/sk/skupper-okf/.scratch/skupper-okf-phase1/assets/gt-prototype/skupper-okf.lepiter'.

props addRegisteredDirectory: dbPath asFileReference.
props save.

Transcript show: 'Registered database: ' , dbPath fullName , String lf.
Transcript show: 'All registered directories:' , String lf.
props registeredDatabaseDirectories do: [:dir |
    Transcript show: '  ' , dir printString , String lf].
Transcript show: 'Properties file: ' , props localFile printString , String lf.

Smalltalk snapshot: false andQuit: true.
