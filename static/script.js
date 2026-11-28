const elemHourModeList = document.getElementById('hourModeList')
const elemIntervalMinutes = document.getElementById('intervalMinutes')
const elemSpeakerList = document.getElementById('speakerList')
const elemStyleList = document.getElementById('styleList')
const elemSaveButton = document.getElementById('saveButton')
const elemTestPlayButton = document.getElementById('testPlayButton')

const hourModeOptions = [
    { value: 'off', text: 'オフ' },
    { value: 'hourly', text: '正時' },
    { value: 'interval', text: '間隔' },
]

async function requestJson(path, options) {
    const response = await fetch(path, options)
    const body = await response.json()
    if (!response.ok) {
        throw new Error(body.message ?? response.statusText)
    }
    return body
}

function renderHourModeList(hourModes) {
    for (let hour = 0; hour < 24; hour++) {
        const elemSelect = document.createElement('select')
        elemSelect.append(...hourModeOptions.map(option => new Option(option.text, option.value)))
        elemSelect.value = hourModes[hour] ?? 'off'

        const elemLabel = document.createElement('label')
        elemLabel.append(`${hour}時`, elemSelect)
        elemHourModeList.append(elemLabel)
    }
}

function renderIntervalMinutes(intervalMinutes) {
    if (intervalMinutes !== 0) {
        elemIntervalMinutes.value = intervalMinutes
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

function setAllHourModes(hourMode) {
    for (const elemSelect of elemHourModeList.querySelectorAll('select')) {
        elemSelect.value = hourMode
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
        hourModes: Array.from(elemHourModeList.querySelectorAll('select'), elemSelect => elemSelect.value),
        intervalMinutes: Number(elemIntervalMinutes.value),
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

    renderHourModeList(config.hourModes ?? [])
    renderIntervalMinutes(config.intervalMinutes)
    renderSpeakerList(speakers, config.speakerUuid)
    renderStyleList(speakers, config.styleId)

    elemSpeakerList.addEventListener('change', () => renderStyleList(speakers, config.styleId))
}

document.getElementById('setAllOffButton').addEventListener('click', () => setAllHourModes('off'))
document.getElementById('setAllHourlyButton').addEventListener('click', () => setAllHourModes('hourly'))
document.getElementById('setAllIntervalButton').addEventListener('click', () => setAllHourModes('interval'))
elemSaveButton.addEventListener('click', () => runWithButtonsDisabled(saveConfig))
elemTestPlayButton.addEventListener('click', () => runWithButtonsDisabled(testPlay))

init().catch(error => {
    console.error(error)
    alert(`設定の読み込みに失敗しました: ${error.message}`)
})
