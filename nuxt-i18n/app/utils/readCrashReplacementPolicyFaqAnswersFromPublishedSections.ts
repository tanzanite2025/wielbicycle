import { parseFragment, serialize, type DefaultTreeAdapterTypes } from 'parse5'
import type { RefundCancellationPolicySection } from '~/types/refundCancellationPolicy'

export function readCrashReplacementPolicyFaqAnswersFromPublishedSections(sections: RefundCancellationPolicySection[]) {
  const answers = new Map<string, string>()

  function collectCrashReplacementAnswers(node: DefaultTreeAdapterTypes.Node) {
    if ('tagName' in node && node.tagName === 'div') {
      const id = node.attrs.find(attribute => attribute.name === 'id')?.value
      if (id?.startsWith('crash-replacement-')) answers.set(id, serialize(node).trim())
    }
    if ('childNodes' in node) node.childNodes.forEach(collectCrashReplacementAnswers)
  }

  for (const section of sections) {
    if (section.body) collectCrashReplacementAnswers(parseFragment(section.body))
  }
  return answers
}
