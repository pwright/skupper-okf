"Load model.json and display intents — CLI smoke test.
 Run with: bin/GlamorousToolkit-cli GlamorousToolkit.image /path/to/load-intents.st"

| modelPath modelJson intents caps |

modelPath := (FileLocator home / 'repos/sk/skupper-okf/generated/skupper/model.json') fullName.

(modelPath asFileReference exists)
    ifFalse: [
        modelPath := (FileLocator home
            / 'repos/sk/skupper-okf/.scratch/skupper-okf-phase1/assets/gt-prototype/model-seed.json') fullName].

Transcript show: 'Loading model from: ' , modelPath , String lf.

modelJson := NeoJSONReader fromString: modelPath asFileReference readStream contents.

intents := modelJson at: 'intents' ifAbsent: [#()].
Transcript show: 'Intents (' , intents size printString , '):' , String lf.
intents do: [:intent |
    Transcript
        show: '  - [' , (intent at: 'id' ifAbsent: ['?']) , '] '
            , (intent at: 'name' ifAbsent: ['(unnamed)'])
            , String lf].

Transcript show: String lf.

caps := modelJson at: 'capabilities' ifAbsent: [#()].
Transcript show: 'Capabilities (' , caps size printString , '):' , String lf.
caps do: [:cap |
    Transcript
        show: '  - ' , (cap at: 'name' ifAbsent: ['(unnamed)']) , String lf].

Smalltalk snapshot: false andQuit: true.
