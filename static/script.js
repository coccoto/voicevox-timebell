const elemHourList = document.getElementById('hourList')
const elemSpeakerList = document.getElementById('speakerList')
const elemStyleList = document.getElementById('styleList')
const elemSaveButton = document.getElementById('saveButton')
const elemTestPlayButton = document.getElementById('testPlayButton')

async function requestJson(path, options) {
    const response = await fetch(path, options)
    const body = await response.json()
    if (!response.ok) {
        throw new Error(body.message ?? response.statusText)
    }
    return body
}

function renderHourList(hourList) {
    for (let hour = 0; hour < 24; hour++) {
        const elemInput = document.createElement('input')
        elemInput.type = 'checkbox'
        elemInput.value = hour
        elemInput.checked = hourList.includes(hour)

        const elemLabel = document.createElement('label')
        elemLabel.append(elemInput, `${hour}時`)
        elemHourList.append(elemLabel)
    }
}

function renderSpeakerList(speakers, selectedSpeakerUuid) {
    for (const speaker of speakers) {
        elemSpeakerList.append(new Option(speaker.name, speaker.speaker_uuid))
    }
    elemSpeakerList.value = selectedSpeakerUuid
}

function renderStyleList(speakers, selectedStyleId) {
    const speaker = speakers.find(speaker => speaker.speaker_uuid === elemSpeakerList.value)
    const styles = speaker ? speaker.styles : []

    elemStyleList.replaceChildren(...styles.map(style => new Option(style.name, style.id)))
    if (styles.some(style => style.id === selectedStyleId)) {
        elemStyleList.value = selectedStyleId
    }
}

function setAllHoursChecked(isChecked) {
    for (const elemInput of elemHourList.querySelectorAll('input')) {
        elemInput.checked = isChecked
    }
}

function setButtonsDisabled(isDisabled) {
    elemSaveButton.disabled = isDisabled
    elemTestPlayButton.disabled = isDisabled
}

async function runWithButtonsDisabled(action) {
    setButtonsDisabled(true)
    try {
        await action()
    } catch (error) {
        console.error(error)
        alert(`エラーが発生しました: ${error.message}`)
    } finally {
        setButtonsDisabled(false)
    }
}

async function saveConfig() {
    if (elemSpeakerList.value === '' || elemStyleList.value === '') {
        alert('音声スタイルを選択してください。')
        return
    }

    const config = {
        hourList: Array.from(elemHourList.querySelectorAll('input:checked'), elemInput => Number(elemInput.value)),
        speakerUuid: elemSpeakerList.value,
        styleId: Number(elemStyleList.value),
    }
    await requestJson('/api/config', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
    })
    alert('保存しました。')
}

async function testPlay() {
    await requestJson('/api/test-play', { method: 'POST' })
}

async function init() {
    const [config, speakers] = await Promise.all([
        requestJson('/api/config', { method: 'GET' }),
        requestJson('/api/speakers', { method: 'GET' }),
    ])

    renderHourList(config.hourList ?? [])
    renderSpeakerList(speakers, config.speakerUuid)
    renderStyleList(speakers, config.styleId)

    elemSpeakerList.addEventListener('change', () => renderStyleList(speakers, config.styleId))
}

document.getElementById('checkAllButton').addEventListener('click', () => setAllHoursChecked(true))
document.getElementById('uncheckAllButton').addEventListener('click', () => setAllHoursChecked(false))
elemSaveButton.addEventListener('click', () => runWithButtonsDisabled(saveConfig))
elemTestPlayButton.addEventListener('click', () => runWithButtonsDisabled(testPlay))

init().catch(error => {
    console.error(error)
    alert(`設定の読み込みに失敗しました: ${error.message}`)
})
