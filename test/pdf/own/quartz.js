ObjC.import('AppKit')
function run(argv) {
  const font = (name, size) => {
    const f = $.NSFont.fontWithNameSize(name, size)
    if (f.isNil()) { throw new Error('no font ' + name) }
    return f
  }
  const parts = [
    ['Bibliothèque municipale\n12, rue de la Forêt\n\n', 'OpenSans-Regular', 11],
    ['Où sont passés les livres ?\n\n', 'OpenSans-Bold', 20],
    ['Chère lectrice, cher lecteur,\n\n', 'OpenSans-Regular', 11],
    ['notre bibliothèque reste fermée du 4 au 15 janvier. Pendant ces deux semaines, une équipe déplace près de 30 000 livres vers la nouvelle salle du premier étage. Les prêts en cours sont prolongés, et vous n’avez rien à faire.\n\n', 'OpenSans-Regular', 11],
    ['À partir du 16 janvier', 'OpenSans-Bold', 11],
    [', l’entrée se trouve côté jardin. Un café, « La Reliure », ouvre le même jour.\n\nNous espérons vous revoir très bientôt.\n', 'OpenSans-Regular', 11],
  ]
  const text = $.NSMutableAttributedString.alloc.init
  for (const [s, name, size] of parts) {
    const start = text.length
    text.mutableString.appendString(s)
    text.addAttributeValueRange('NSFont', font(name, size), $.NSMakeRange(start, text.length - start))
  }
  const view = $.NSTextView.alloc.initWithFrame($.NSMakeRect(0, 0, 480, 640))
  view.textStorage.setAttributedString(text)
  view.dataWithPDFInsideRect(view.bounds).writeToFileAtomically(argv[0], true)
}
